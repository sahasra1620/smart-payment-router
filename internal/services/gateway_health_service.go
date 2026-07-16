package services

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/SPR/smart-payment-router/internal/models"
	"github.com/SPR/smart-payment-router/internal/repositories"
	"github.com/SPR/smart-payment-router/internal/utils"
	"go.uber.org/zap"
)

const (
	gatewayHealthKeyPrefix = "gw:health:"
	allGatewaysKey         = "gw:all"
)

// GatewayHealthService manages gateway health state with a Redis cache layer.
// Read path:  Redis → PostgreSQL (on cache miss)
// Write path: PostgreSQL → invalidate Redis key
type GatewayHealthService struct {
	gatewayRepo repositories.GatewayRepository
	redis       *redis.Client
	cacheTTL    time.Duration
}

// NewGatewayHealthService wires the health service.
func NewGatewayHealthService(
	gatewayRepo repositories.GatewayRepository,
	redisClient *redis.Client,
	cacheTTLSeconds int,
) *GatewayHealthService {
	return &GatewayHealthService{
		gatewayRepo: gatewayRepo,
		redis:       redisClient,
		cacheTTL:    time.Duration(cacheTTLSeconds) * time.Second,
	}
}

// GetGateway returns a single gateway, preferring the Redis cache.
func (s *GatewayHealthService) GetGateway(ctx context.Context, id string) (*models.Gateway, error) {
	key := gatewayHealthKeyPrefix + id

	// ── Cache read ────────────────────────────────────────────────────────────
	if s.redis != nil {
		cached, err := s.redis.Get(ctx, key).Bytes()
		if err == nil {
			var gw models.Gateway
			if jsonErr := json.Unmarshal(cached, &gw); jsonErr == nil {
				utils.Log.Debug("gateway cache hit", zap.String("id", id))
				return &gw, nil
			}
		}
	}

	// ── Cache miss: load from DB ───────────────────────────────────────────────
	utils.Log.Debug("gateway cache miss — loading from DB", zap.String("id", id))
	gw, err := s.gatewayRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if s.redis != nil {
		s.cacheGateway(ctx, key, gw)
	}
	return gw, nil
}

// ListAllHealth returns health snapshots for all gateways, using a cached list.
func (s *GatewayHealthService) ListAllHealth(ctx context.Context) ([]models.Gateway, error) {
	if s.redis != nil {
		cached, err := s.redis.Get(ctx, allGatewaysKey).Bytes()
		if err == nil {
			var gateways []models.Gateway
			if jsonErr := json.Unmarshal(cached, &gateways); jsonErr == nil {
				utils.Log.Debug("all-gateways cache hit")
				return gateways, nil
			}
		}
	}

	gateways, err := s.gatewayRepo.ListAll(ctx)
	if err != nil {
		return nil, err
	}

	if s.redis != nil {
		if data, jsonErr := json.Marshal(gateways); jsonErr == nil {
			s.redis.Set(ctx, allGatewaysKey, data, s.cacheTTL)
		}
	}

	return gateways, nil
}

// UpdateStatus changes a gateway's operational status and invalidates the cache.
func (s *GatewayHealthService) UpdateStatus(ctx context.Context, id string, status models.GatewayStatus) error {
	if err := s.gatewayRepo.UpdateStatus(ctx, id, status); err != nil {
		return fmt.Errorf("health service UpdateStatus: %w", err)
	}
	s.invalidate(ctx, id)
	utils.Log.Info("gateway status updated",
		zap.String("id", id),
		zap.String("status", string(status)),
	)
	return nil
}

// RecordOutcome updates health metrics after a gateway simulator call.
// It uses an exponential moving average so recent results are weighted higher.
func (s *GatewayHealthService) RecordOutcome(ctx context.Context, gatewayID string, latencyMS float64, success bool) error {
	gw, err := s.gatewayRepo.GetByID(ctx, gatewayID)
	if err != nil {
		return err
	}

	const alpha = 0.1 // EMA smoothing factor

	gw.RequestCount++
	gw.AverageLatency = alpha*latencyMS + (1-alpha)*gw.AverageLatency

	if success {
		gw.SuccessRate = alpha*100 + (1-alpha)*gw.SuccessRate
		gw.FailureRate = alpha*0 + (1-alpha)*gw.FailureRate
	} else {
		now := time.Now()
		gw.LastFailureAt = &now
		gw.SuccessRate = alpha*0 + (1-alpha)*gw.SuccessRate
		gw.FailureRate = alpha*100 + (1-alpha)*gw.FailureRate

		// Auto-degrade if failure rate crosses 50%.
		if gw.FailureRate > 50 && gw.Status == models.GatewayStatusUp {
			gw.Status = models.GatewayStatusDegraded
			utils.Log.Warn("gateway auto-degraded due to high failure rate",
				zap.String("gateway", gatewayID),
				zap.Float64("failure_rate", gw.FailureRate),
			)
		}
	}

	if err := s.gatewayRepo.UpdateHealth(ctx, gw); err != nil {
		return fmt.Errorf("health service RecordOutcome: %w", err)
	}

	s.invalidate(ctx, gatewayID)
	return nil
}

// cacheGateway serialises and stores a gateway in Redis.
func (s *GatewayHealthService) cacheGateway(ctx context.Context, key string, gw *models.Gateway) {
	data, err := json.Marshal(gw)
	if err != nil {
		utils.Log.Error("failed to marshal gateway for cache", zap.Error(err))
		return
	}
	s.redis.Set(ctx, key, data, s.cacheTTL)
}

// invalidate removes the per-gateway and the all-gateways cache entries.
func (s *GatewayHealthService) invalidate(ctx context.Context, gatewayID string) {
	if s.redis != nil {
		s.redis.Del(ctx, gatewayHealthKeyPrefix+gatewayID, allGatewaysKey)
	}
}
