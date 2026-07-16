package rules

import (
	"github.com/SPR/smart-payment-router/internal/models"
	"github.com/SPR/smart-payment-router/internal/router"
	"github.com/SPR/smart-payment-router/internal/utils"
	"go.uber.org/zap"
)

// SuccessRateRule implements Rule 2:
// Selects the gateway with the highest success rate.
// Activated when merchant strategy is "success_rate" (the default).
type SuccessRateRule struct{}

func (r *SuccessRateRule) Name() string { return "SuccessRateRule" }

func (r *SuccessRateRule) Evaluate(ctx *router.RuleContext) (bool, error) {
	if ctx.Merchant.RoutingStrategy != models.StrategySuccessRate {
		return false, nil
	}
	if len(ctx.Candidates) == 0 {
		return false, nil
	}

	best := ctx.Candidates[0]
	for _, gw := range ctx.Candidates[1:] {
		if gw.SuccessRate > best.SuccessRate {
			best = gw
		}
	}

	utils.Log.Debug("rule: highest success rate gateway selected",
		zap.String("rule", r.Name()),
		zap.String("gateway", best.ID),
		zap.Float64("success_rate", best.SuccessRate),
	)

	ctx.Result.SelectedGateway = best
	ctx.Result.Reason = models.ReasonHighestSuccessRate
	return true, nil
}
