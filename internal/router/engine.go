package router

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/SPR/smart-payment-router/internal/models"
	"github.com/SPR/smart-payment-router/internal/repositories"
	"github.com/SPR/smart-payment-router/internal/utils"
	"go.uber.org/zap"
)

// ErrNoGatewayAvailable is returned when all gateways are filtered out.
var ErrNoGatewayAvailable = errors.New("no gateway available for this request")

// Engine evaluates the rule chain and produces a RoutingResult.
type Engine struct {
	merchantRepo repositories.MerchantRepository
	gatewayRepo  repositories.GatewayRepository
	rules        []Rule
	latencyMS    float64
}

// NewEngine constructs a routing engine with a fixed, ordered rule chain.
// Rule order matters: filters run first, selectors run after.
func NewEngine(
	merchantRepo repositories.MerchantRepository,
	gatewayRepo repositories.GatewayRepository,
	rules []Rule,
	latencyThresholdMS float64,
) *Engine {
	return &Engine{
		merchantRepo: merchantRepo,
		gatewayRepo:  gatewayRepo,
		rules:        rules,
		latencyMS:    latencyThresholdMS,
	}
}

// Route runs the full rule chain for the given request and returns a decision.
func (e *Engine) Route(ctx context.Context, req RoutingRequest) (*RoutingResult, error) {
	start := time.Now()

	merchant, err := e.merchantRepo.GetByID(ctx, req.MerchantID)
	if err != nil {
		return nil, fmt.Errorf("engine: fetch merchant: %w", err)
	}

	if !merchant.Active {
		return nil, fmt.Errorf("engine: merchant %s is inactive", req.MerchantID)
	}

	gateways, err := e.gatewayRepo.ListActive(ctx)
	if err != nil {
		return nil, fmt.Errorf("engine: fetch gateways: %w", err)
	}

	// Convert slice to pointer slice so rules can mutate candidates in-place.
	candidates := make([]*models.Gateway, len(gateways))
	for i := range gateways {
		candidates[i] = &gateways[i]
	}

	ruleCtx := &RuleContext{
		Request:            req,
		Merchant:           merchant,
		Candidates:         candidates,
		Result:             &RoutingResult{},
		LatencyThresholdMS: e.latencyMS,
	}

	for _, rule := range e.rules {
		done, err := rule.Evaluate(ruleCtx)
		if err != nil {
			utils.Log.Error("rule evaluation error",
				zap.String("rule", rule.Name()),
				zap.Error(err),
			)
			return nil, fmt.Errorf("engine: rule %s: %w", rule.Name(), err)
		}
		if done {
			utils.Log.Debug("rule chain resolved",
				zap.String("rule", rule.Name()),
			)
			break
		}
	}

	result := ruleCtx.Result
	result.LatencyMS = float64(time.Since(start).Milliseconds())

	if result.SelectedGateway == nil {
		return nil, ErrNoGatewayAvailable
	}

	result.Status = models.RoutingStatusSuccess
	return result, nil
}
