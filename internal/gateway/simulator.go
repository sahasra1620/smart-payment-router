package gateway

import (
	"context"
	"math/rand"
	"time"

	"github.com/SPR/smart-payment-router/internal/models"
	"github.com/SPR/smart-payment-router/internal/utils"
	"go.uber.org/zap"
)

// SimulatorResponse is the outcome returned by a gateway simulator call.
type SimulatorResponse struct {
	GatewayID string
	Status    models.RoutingStatus
	LatencyMS float64
	Message   string
}

// SimulatorConfig controls the probability distribution for a single gateway.
type SimulatorConfig struct {
	GatewayID       string
	SuccessProb     float64 // 0.0 – 1.0
	TimeoutProb     float64 // 0.0 – 1.0  (remainder = failure)
	MinLatencyMS    float64
	MaxLatencyMS    float64
}

// Simulator mimics a real payment gateway's non-deterministic behaviour.
type Simulator struct {
	configs map[string]SimulatorConfig
	rng     *rand.Rand
}

// DefaultConfigs returns the three pre-configured gateway simulators.
func DefaultConfigs() []SimulatorConfig {
	return []SimulatorConfig{
		{
			GatewayID:    "gw_alpha",
			SuccessProb:  0.90,
			TimeoutProb:  0.03,
			MinLatencyMS: 80,
			MaxLatencyMS: 180,
		},
		{
			GatewayID:    "gw_beta",
			SuccessProb:  0.80,
			TimeoutProb:  0.07,
			MinLatencyMS: 150,
			MaxLatencyMS: 280,
		},
		{
			GatewayID:    "gw_gamma",
			SuccessProb:  0.70,
			TimeoutProb:  0.10,
			MinLatencyMS: 300,
			MaxLatencyMS: 500,
		},
	}
}

// NewSimulator builds a Simulator from a list of gateway configs.
func NewSimulator(configs []SimulatorConfig) *Simulator {
	m := make(map[string]SimulatorConfig, len(configs))
	for _, c := range configs {
		m[c.GatewayID] = c
	}
	return &Simulator{
		configs: m,
		//nolint:gosec // non-cryptographic RNG is intentional for simulation
		rng: rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// Call simulates dispatching a payment to a gateway and returns the outcome.
// It blocks for a realistic latency duration before returning.
func (s *Simulator) Call(ctx context.Context, gatewayID string) SimulatorResponse {
	cfg, ok := s.configs[gatewayID]
	if !ok {
		// Unknown gateway — treat as immediate failure.
		return SimulatorResponse{
			GatewayID: gatewayID,
			Status:    models.RoutingStatusFailed,
			LatencyMS: 0,
			Message:   "unknown gateway",
		}
	}

	// Simulate network latency.
	latency := cfg.MinLatencyMS + s.rng.Float64()*(cfg.MaxLatencyMS-cfg.MinLatencyMS)
	select {
	case <-ctx.Done():
		return SimulatorResponse{
			GatewayID: gatewayID,
			Status:    models.RoutingStatusTimeout,
			LatencyMS: latency,
			Message:   "context cancelled before gateway responded",
		}
	case <-time.After(time.Duration(latency) * time.Millisecond):
	}

	roll := s.rng.Float64()
	var status models.RoutingStatus
	var message string

	switch {
	case roll < cfg.SuccessProb:
		status = models.RoutingStatusSuccess
		message = "payment accepted"
	case roll < cfg.SuccessProb+cfg.TimeoutProb:
		status = models.RoutingStatusTimeout
		message = "gateway timeout"
	default:
		status = models.RoutingStatusFailed
		message = "gateway declined"
	}

	utils.Log.Debug("gateway simulator response",
		zap.String("gateway", gatewayID),
		zap.String("status", string(status)),
		zap.Float64("latency_ms", latency),
	)

	return SimulatorResponse{
		GatewayID: gatewayID,
		Status:    status,
		LatencyMS: latency,
		Message:   message,
	}
}
