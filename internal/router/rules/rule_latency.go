package rules

import (
	"github.com/SPR/smart-payment-router/internal/router"
	"github.com/SPR/smart-payment-router/internal/utils"
	"go.uber.org/zap"
)

// LatencyRule implements Rule 3:
// If a gateway's average latency exceeds the configured threshold, skip it.
// Only applied when more than one candidate remains so we never reject all gateways.
type LatencyRule struct{}

func (r *LatencyRule) Name() string { return "LatencyRule" }

func (r *LatencyRule) Evaluate(ctx *router.RuleContext) (bool, error) {
	if len(ctx.Candidates) <= 1 {
		// Don't filter the last gateway — something is better than nothing.
		return false, nil
	}

	threshold := ctx.LatencyThresholdMS
	filtered := ctx.Candidates[:0]
	for _, gw := range ctx.Candidates {
		if gw.AverageLatency <= threshold {
			filtered = append(filtered, gw)
		} else {
			utils.Log.Debug("rule: gateway excluded (high latency)",
				zap.String("rule", r.Name()),
				zap.String("gateway", gw.ID),
				zap.Float64("latency_ms", gw.AverageLatency),
				zap.Float64("threshold_ms", threshold),
			)
		}
	}

	// Guard: if filtering removed everything, restore the full list.
	// This prevents a latency spike from causing a total routing failure.
	if len(filtered) == 0 {
		return false, nil
	}

	ctx.Candidates = filtered
	return false, nil
}
