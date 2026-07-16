package rules

import (
	"github.com/SPR/smart-payment-router/internal/models"
	"github.com/SPR/smart-payment-router/internal/router"
	"github.com/SPR/smart-payment-router/internal/utils"
	"go.uber.org/zap"
)

// PreferredGatewayRule implements Rule 1:
// If the merchant has a preferred gateway, use it — unless that gateway is DOWN.
type PreferredGatewayRule struct{}

func (r *PreferredGatewayRule) Name() string { return "PreferredGatewayRule" }

func (r *PreferredGatewayRule) Evaluate(ctx *router.RuleContext) (bool, error) {
	preferredID := ctx.Merchant.PreferredGateway
	if preferredID == "" {
		return false, nil
	}

	for _, gw := range ctx.Candidates {
		if gw.ID == preferredID {
			utils.Log.Debug("rule: preferred gateway selected",
				zap.String("rule", r.Name()),
				zap.String("gateway", gw.ID),
			)
			ctx.Result.SelectedGateway = gw
			ctx.Result.Reason = models.ReasonPreferredGateway
			return true, nil
		}
	}

	// Preferred gateway exists but is not in candidates (DOWN or filtered out).
	utils.Log.Info("rule: preferred gateway unavailable, falling through",
		zap.String("rule", r.Name()),
		zap.String("preferred", preferredID),
	)
	return false, nil
}
