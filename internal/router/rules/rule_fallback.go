package rules

import (
	"github.com/SPR/smart-payment-router/internal/models"
	"github.com/SPR/smart-payment-router/internal/router"
	"github.com/SPR/smart-payment-router/internal/utils"
	"go.uber.org/zap"
)

// FallbackRule is always the last rule in the chain.
// If no prior rule has selected a gateway, it picks the highest-priority
// remaining candidate. This covers round-robin and any unhandled strategy.
type FallbackRule struct{}

func (r *FallbackRule) Name() string { return "FallbackRule" }

func (r *FallbackRule) Evaluate(ctx *router.RuleContext) (bool, error) {
	// A rule upstream already made a selection — nothing to do.
	if ctx.Result.SelectedGateway != nil {
		return true, nil
	}
	if len(ctx.Candidates) == 0 {
		return false, nil
	}

	// Candidates are pre-sorted by priority (ascending = higher priority first).
	selected := ctx.Candidates[0]

	utils.Log.Debug("rule: fallback gateway selected",
		zap.String("rule", r.Name()),
		zap.String("gateway", selected.ID),
	)

	ctx.Result.SelectedGateway = selected
	ctx.Result.Reason = models.ReasonFallback
	return true, nil
}
