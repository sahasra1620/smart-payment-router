package rules

import (
	"github.com/SPR/smart-payment-router/internal/models"
	"github.com/SPR/smart-payment-router/internal/router"
	"github.com/SPR/smart-payment-router/internal/utils"
	"go.uber.org/zap"
)

// GatewayDownRule implements Rule 4:
// Removes any gateway whose status is DOWN from the candidate list.
// This filter always runs — it never short-circuits the chain (done=false).
type GatewayDownRule struct{}

func (r *GatewayDownRule) Name() string { return "GatewayDownRule" }

func (r *GatewayDownRule) Evaluate(ctx *router.RuleContext) (bool, error) {
	filtered := make([]*models.Gateway, 0, len(ctx.Candidates))
	for _, gw := range ctx.Candidates {
		if gw.Status == models.GatewayStatusDown {
			utils.Log.Debug("rule: removing DOWN gateway from candidates",
				zap.String("rule", r.Name()),
				zap.String("gateway", gw.ID),
			)
			continue
		}
		filtered = append(filtered, gw)
	}
	ctx.Candidates = filtered
	return false, nil
}
