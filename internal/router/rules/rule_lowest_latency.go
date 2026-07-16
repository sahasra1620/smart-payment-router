package rules

import (
	"github.com/SPR/smart-payment-router/internal/models"
	"github.com/SPR/smart-payment-router/internal/router"
	"github.com/SPR/smart-payment-router/internal/utils"
	"go.uber.org/zap"
)

// LowestLatencyRule selects the gateway with the lowest average latency.
// Activated when merchant strategy is "lowest_latency".
type LowestLatencyRule struct{}

func (r *LowestLatencyRule) Name() string { return "LowestLatencyRule" }

func (r *LowestLatencyRule) Evaluate(ctx *router.RuleContext) (bool, error) {
	if ctx.Merchant.RoutingStrategy != models.StrategyLowestLatency {
		return false, nil
	}
	if len(ctx.Candidates) == 0 {
		return false, nil
	}

	best := ctx.Candidates[0]
	for _, gw := range ctx.Candidates[1:] {
		if gw.AverageLatency < best.AverageLatency {
			best = gw
		}
	}

	utils.Log.Debug("rule: lowest latency gateway selected",
		zap.String("rule", r.Name()),
		zap.String("gateway", best.ID),
		zap.Float64("latency_ms", best.AverageLatency),
	)

	ctx.Result.SelectedGateway = best
	ctx.Result.Reason = models.ReasonLowestLatency
	return true, nil
}
