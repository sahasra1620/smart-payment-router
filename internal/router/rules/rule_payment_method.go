package rules

import (
	"github.com/SPR/smart-payment-router/internal/router"
	"github.com/SPR/smart-payment-router/internal/utils"
	"go.uber.org/zap"
)

// PaymentMethodRule implements Rule 6:
// Removes gateways that do not support the requested payment method.
type PaymentMethodRule struct{}

func (r *PaymentMethodRule) Name() string { return "PaymentMethodRule" }

func (r *PaymentMethodRule) Evaluate(ctx *router.RuleContext) (bool, error) {
	method := ctx.Request.PaymentMethod
	filtered := ctx.Candidates[:0]

	for _, gw := range ctx.Candidates {
		if !gw.SupportsMethod(method) {
			utils.Log.Debug("rule: gateway does not support payment method",
				zap.String("rule", r.Name()),
				zap.String("gateway", gw.ID),
				zap.String("method", string(method)),
			)
			continue
		}
		filtered = append(filtered, gw)
	}

	ctx.Candidates = filtered
	return false, nil
}
