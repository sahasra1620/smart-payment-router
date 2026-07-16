package services

import (
	"context"
	"fmt"

	"github.com/SPR/smart-payment-router/internal/gateway"
	"github.com/SPR/smart-payment-router/internal/models"
	"github.com/SPR/smart-payment-router/internal/repositories"
	"github.com/SPR/smart-payment-router/internal/router"
	"github.com/SPR/smart-payment-router/internal/utils"
	"go.uber.org/zap"
)

// RoutingService orchestrates the routing engine, gateway simulation,
// retry/fallback logic, health metric updates, and history persistence.
type RoutingService struct {
	engine        *router.Engine
	simulator     *gateway.Simulator
	historyRepo   repositories.RoutingHistoryRepository
	gatewayRepo   repositories.GatewayRepository
	healthService *GatewayHealthService
}

// NewRoutingService wires all dependencies together.
func NewRoutingService(
	engine *router.Engine,
	simulator *gateway.Simulator,
	historyRepo repositories.RoutingHistoryRepository,
	gatewayRepo repositories.GatewayRepository,
	healthService *GatewayHealthService,
) *RoutingService {
	return &RoutingService{
		engine:        engine,
		simulator:     simulator,
		historyRepo:   historyRepo,
		gatewayRepo:   gatewayRepo,
		healthService: healthService,
	}
}

// RoutePayment runs the full routing flow for a payment request.
// Handles retries (Rule 7) and automatic fallback (Rule 8).
func (s *RoutingService) RoutePayment(ctx context.Context, req router.RoutingRequest) (*models.RoutingHistory, error) {
	// Step 1: engine selects the best gateway via the rule chain.
	result, err := s.engine.Route(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("routing service: engine: %w", err)
	}

	selected := result.SelectedGateway
	utils.Log.Info("gateway selected",
		zap.String("payment_id", req.PaymentID),
		zap.String("gateway", selected.ID),
		zap.String("reason", string(result.Reason)),
	)

	// Step 2: simulate the gateway call.
	resp := s.simulator.Call(ctx, selected.ID)
	result.LatencyMS = resp.LatencyMS
	s.recordOutcome(ctx, selected.ID, resp.LatencyMS, resp.Status == models.RoutingStatusSuccess)

	// Step 3: Rule 7 — retry once on timeout.
	if resp.Status == models.RoutingStatusTimeout {
		utils.Log.Info("gateway timeout — retrying",
			zap.String("payment_id", req.PaymentID),
			zap.String("gateway", selected.ID),
		)
		resp = s.simulator.Call(ctx, selected.ID)
		result.RetryCount = 1
		result.LatencyMS += resp.LatencyMS
		s.recordOutcome(ctx, selected.ID, resp.LatencyMS, resp.Status == models.RoutingStatusSuccess)
	}

	// Step 4: Rule 8 — on continued failure, try a fallback gateway.
	if resp.Status != models.RoutingStatusSuccess {
		fallback, fbErr := s.pickFallback(ctx, req, selected.ID)
		if fbErr != nil {
			utils.Log.Warn("no fallback gateway available",
				zap.String("payment_id", req.PaymentID),
				zap.Error(fbErr),
			)
			result.Status = models.RoutingStatusFailed
			result.ErrorMessage = resp.Message
		} else {
			utils.Log.Info("falling back to alternate gateway",
				zap.String("payment_id", req.PaymentID),
				zap.String("fallback", fallback.ID),
			)
			result.FallbackGateway = fallback
			fbResp := s.simulator.Call(ctx, fallback.ID)
			result.LatencyMS += fbResp.LatencyMS
			s.recordOutcome(ctx, fallback.ID, fbResp.LatencyMS, fbResp.Status == models.RoutingStatusSuccess)

			if fbResp.Status == models.RoutingStatusSuccess {
				result.Status = models.RoutingStatusSuccess
				result.Reason = models.ReasonFallback
				result.SelectedGateway = fallback
			} else {
				result.Status = models.RoutingStatusFailed
				result.ErrorMessage = fbResp.Message
			}
		}
	} else {
		result.Status = models.RoutingStatusSuccess
		if result.RetryCount > 0 {
			result.Reason = models.ReasonRetrySuccess
		}
	}

	// Step 5: persist the routing decision (non-fatal on error).
	history := s.buildHistory(req, result)
	if err := s.historyRepo.Create(ctx, history); err != nil {
		utils.Log.Error("failed to persist routing history",
			zap.String("payment_id", req.PaymentID),
			zap.Error(err),
		)
	}

	return history, nil
}

// pickFallback returns the best available gateway excluding the one that failed.
func (s *RoutingService) pickFallback(ctx context.Context, req router.RoutingRequest, excludeID string) (*models.Gateway, error) {
	gateways, err := s.gatewayRepo.ListActive(ctx)
	if err != nil {
		return nil, err
	}
	for _, gw := range gateways {
		if gw.ID == excludeID {
			continue
		}
		if !gw.SupportsMethod(req.PaymentMethod) {
			continue
		}
		if req.Amount < gw.MinimumAmount || req.Amount > gw.MaximumAmount {
			continue
		}
		return &gw, nil
	}
	return nil, fmt.Errorf("no fallback gateway for payment %s", req.PaymentID)
}

// recordOutcome fires-and-forgets a health metric update; errors are logged only.
func (s *RoutingService) recordOutcome(ctx context.Context, gatewayID string, latencyMS float64, success bool) {
	if err := s.healthService.RecordOutcome(ctx, gatewayID, latencyMS, success); err != nil {
		utils.Log.Error("failed to record gateway outcome",
			zap.String("gateway", gatewayID),
			zap.Error(err),
		)
	}
}

func (s *RoutingService) buildHistory(req router.RoutingRequest, result *router.RoutingResult) *models.RoutingHistory {
	fallbackID := ""
	if result.FallbackGateway != nil {
		fallbackID = result.FallbackGateway.ID
	}
	return &models.RoutingHistory{
		PaymentID:       req.PaymentID,
		MerchantID:      req.MerchantID,
		Amount:          req.Amount,
		PaymentMethod:   req.PaymentMethod,
		SelectedGateway: result.SelectedGateway.ID,
		FallbackGateway: fallbackID,
		RoutingReason:   result.Reason,
		RetryCount:      result.RetryCount,
		LatencyMS:       result.LatencyMS,
		Status:          result.Status,
		ErrorMessage:    result.ErrorMessage,
	}
}
