package rules

import (
	"github.com/SPR/smart-payment-router/internal/router"
	"github.com/SPR/smart-payment-router/internal/utils"
	"go.uber.org/zap"
)

// AmountLimitRule implements Rule 5:
// Removes gateways where the payment amount falls outside their min/max range.
type AmountLimitRule struct{}

func (r *AmountLimitRule) Name() string { return "AmountLimitRule" }

func (r *AmountLimitRule) Evaluate(ctx *router.RuleContext) (bool, error) {
	amount := ctx.Request.Amount
	filtered := ctx.Candidates[:0]

	for _, gw := range ctx.Candidates {
		if amount < gw.MinimumAmount || amount > gw.MaximumAmount {
			utils.Log.Debug("rule: amount outside gateway limits",
				zap.String("rule", r.Name()),
				zap.String("gateway", gw.ID),
				zap.Float64("amount", amount),
				zap.Float64("min", gw.MinimumAmount),
				zap.Float64("max", gw.MaximumAmount),
			)
			continue
		}
		filtered = append(filtered, gw)
	}

	ctx.Candidates = filtered
	return false, nil
}
