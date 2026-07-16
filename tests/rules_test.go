package tests

import (
	"testing"

	"github.com/SPR/smart-payment-router/internal/models"
	"github.com/SPR/smart-payment-router/internal/router"
	"github.com/SPR/smart-payment-router/internal/router/rules"
	"github.com/SPR/smart-payment-router/tests/fixtures"
)

// ── helpers ───────────────────────────────────────────────────────────────────

func makeCtx(merchant *models.Merchant, gateways []*models.Gateway, method models.PaymentMethod, amount float64) *router.RuleContext {
	return &router.RuleContext{
		Request: router.RoutingRequest{
			PaymentID:     "pay_test",
			MerchantID:    merchant.ID,
			Amount:        amount,
			PaymentMethod: method,
		},
		Merchant:           merchant,
		Candidates:         gateways,
		Result:             &router.RoutingResult{},
		LatencyThresholdMS: 300,
	}
}

func ptrs(gws ...*models.Gateway) []*models.Gateway { return gws }

// ── GatewayDownRule ───────────────────────────────────────────────────────────

func TestGatewayDownRule_FiltersDownGateways(t *testing.T) {
	rule := &rules.GatewayDownRule{}
	up := fixtures.Gateway("gw_up")
	down := fixtures.Gateway("gw_down", fixtures.WithStatus(models.GatewayStatusDown))
	degraded := fixtures.Gateway("gw_deg", fixtures.WithStatus(models.GatewayStatusDegraded))

	ctx := makeCtx(fixtures.Merchant("m1", models.StrategySuccessRate, ""), ptrs(up, down, degraded), models.PaymentMethodUPI, 100)
	done, err := rule.Evaluate(ctx)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if done {
		t.Fatal("GatewayDownRule should never return done=true")
	}
	if len(ctx.Candidates) != 2 {
		t.Fatalf("expected 2 candidates, got %d", len(ctx.Candidates))
	}
	for _, gw := range ctx.Candidates {
		if gw.Status == models.GatewayStatusDown {
			t.Errorf("DOWN gateway %s should have been filtered", gw.ID)
		}
	}
}

func TestGatewayDownRule_AllDown_EmptyCandidates(t *testing.T) {
	rule := &rules.GatewayDownRule{}
	ctx := makeCtx(
		fixtures.Merchant("m1", models.StrategySuccessRate, ""),
		ptrs(
			fixtures.Gateway("gw1", fixtures.WithStatus(models.GatewayStatusDown)),
			fixtures.Gateway("gw2", fixtures.WithStatus(models.GatewayStatusDown)),
		),
		models.PaymentMethodUPI, 100,
	)
	rule.Evaluate(ctx) //nolint:errcheck
	if len(ctx.Candidates) != 0 {
		t.Fatalf("expected 0 candidates when all are DOWN, got %d", len(ctx.Candidates))
	}
}

// ── PaymentMethodRule ─────────────────────────────────────────────────────────

func TestPaymentMethodRule_FiltersUnsupportedMethod(t *testing.T) {
	rule := &rules.PaymentMethodRule{}
	upiGW := fixtures.Gateway("gw_upi", fixtures.WithUPI(true))
	noUPI := fixtures.Gateway("gw_noupi", fixtures.WithUPI(false))

	ctx := makeCtx(fixtures.Merchant("m1", models.StrategySuccessRate, ""), ptrs(upiGW, noUPI), models.PaymentMethodUPI, 100)
	rule.Evaluate(ctx) //nolint:errcheck

	if len(ctx.Candidates) != 1 || ctx.Candidates[0].ID != "gw_upi" {
		t.Fatalf("expected only gw_upi to remain, got %v", ctx.Candidates)
	}
}

func TestPaymentMethodRule_AllSupport_NoneFiltered(t *testing.T) {
	rule := &rules.PaymentMethodRule{}
	gws := ptrs(fixtures.Gateway("gw1"), fixtures.Gateway("gw2"))
	ctx := makeCtx(fixtures.Merchant("m1", models.StrategySuccessRate, ""), gws, models.PaymentMethodUPI, 100)
	rule.Evaluate(ctx) //nolint:errcheck
	if len(ctx.Candidates) != 2 {
		t.Fatalf("expected 2 candidates, got %d", len(ctx.Candidates))
	}
}

// ── AmountLimitRule ───────────────────────────────────────────────────────────

func TestAmountLimitRule_FiltersGatewayWithLowMaxAmount(t *testing.T) {
	rule := &rules.AmountLimitRule{}
	small := fixtures.Gateway("gw_small", fixtures.WithMaxAmount(100))
	large := fixtures.Gateway("gw_large", fixtures.WithMaxAmount(1000000))

	ctx := makeCtx(fixtures.Merchant("m1", models.StrategySuccessRate, ""), ptrs(small, large), models.PaymentMethodUPI, 5000)
	rule.Evaluate(ctx) //nolint:errcheck

	if len(ctx.Candidates) != 1 || ctx.Candidates[0].ID != "gw_large" {
		t.Fatalf("expected only gw_large to remain")
	}
}

func TestAmountLimitRule_AmountWithinRange_NoneFiltered(t *testing.T) {
	rule := &rules.AmountLimitRule{}
	gws := ptrs(fixtures.Gateway("gw1"), fixtures.Gateway("gw2"))
	ctx := makeCtx(fixtures.Merchant("m1", models.StrategySuccessRate, ""), gws, models.PaymentMethodUPI, 500)
	rule.Evaluate(ctx) //nolint:errcheck
	if len(ctx.Candidates) != 2 {
		t.Fatalf("expected 2 candidates, got %d", len(ctx.Candidates))
	}
}

// ── LatencyRule ───────────────────────────────────────────────────────────────

func TestLatencyRule_FiltersHighLatency(t *testing.T) {
	rule := &rules.LatencyRule{}
	fast := fixtures.Gateway("gw_fast", fixtures.WithLatency(100))
	slow := fixtures.Gateway("gw_slow", fixtures.WithLatency(500))

	ctx := makeCtx(fixtures.Merchant("m1", models.StrategySuccessRate, ""), ptrs(fast, slow), models.PaymentMethodUPI, 100)
	ctx.LatencyThresholdMS = 300
	rule.Evaluate(ctx) //nolint:errcheck

	if len(ctx.Candidates) != 1 || ctx.Candidates[0].ID != "gw_fast" {
		t.Fatalf("expected only gw_fast to remain")
	}
}

func TestLatencyRule_PreservesLastGateway_WhenAllExceedThreshold(t *testing.T) {
	// Safety guard: if all gateways exceed threshold, none should be filtered.
	rule := &rules.LatencyRule{}
	gws := ptrs(
		fixtures.Gateway("gw1", fixtures.WithLatency(400)),
		fixtures.Gateway("gw2", fixtures.WithLatency(500)),
	)
	ctx := makeCtx(fixtures.Merchant("m1", models.StrategySuccessRate, ""), gws, models.PaymentMethodUPI, 100)
	ctx.LatencyThresholdMS = 300
	rule.Evaluate(ctx) //nolint:errcheck

	if len(ctx.Candidates) == 0 {
		t.Fatal("LatencyRule must not remove all candidates")
	}
}

// ── PreferredGatewayRule ──────────────────────────────────────────────────────

func TestPreferredGatewayRule_SelectsPreferredWhenAvailable(t *testing.T) {
	rule := &rules.PreferredGatewayRule{}
	preferred := fixtures.Gateway("gw_preferred")
	other := fixtures.Gateway("gw_other")

	merchant := fixtures.Merchant("m1", models.StrategyPreferred, "gw_preferred")
	ctx := makeCtx(merchant, ptrs(preferred, other), models.PaymentMethodUPI, 100)

	done, err := rule.Evaluate(ctx)
	if err != nil || !done {
		t.Fatalf("expected done=true, got done=%v err=%v", done, err)
	}
	if ctx.Result.SelectedGateway.ID != "gw_preferred" {
		t.Errorf("expected gw_preferred, got %s", ctx.Result.SelectedGateway.ID)
	}
	if ctx.Result.Reason != models.ReasonPreferredGateway {
		t.Errorf("expected reason PREFERRED_GATEWAY, got %s", ctx.Result.Reason)
	}
}

func TestPreferredGatewayRule_FallsThrough_WhenPreferredIsDown(t *testing.T) {
	// The preferred gateway was already filtered by GatewayDownRule, so it's
	// not in candidates — rule should fall through (done=false).
	rule := &rules.PreferredGatewayRule{}
	other := fixtures.Gateway("gw_other")

	merchant := fixtures.Merchant("m1", models.StrategyPreferred, "gw_down")
	ctx := makeCtx(merchant, ptrs(other), models.PaymentMethodUPI, 100)

	done, err := rule.Evaluate(ctx)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if done {
		t.Fatal("should fall through when preferred is not in candidates")
	}
	if ctx.Result.SelectedGateway != nil {
		t.Fatal("should not have selected a gateway")
	}
}

func TestPreferredGatewayRule_NoPreferred_FallsThrough(t *testing.T) {
	rule := &rules.PreferredGatewayRule{}
	merchant := fixtures.Merchant("m1", models.StrategySuccessRate, "") // no preference
	ctx := makeCtx(merchant, ptrs(fixtures.Gateway("gw1")), models.PaymentMethodUPI, 100)

	done, _ := rule.Evaluate(ctx)
	if done {
		t.Fatal("should fall through when merchant has no preferred gateway")
	}
}

// ── SuccessRateRule ───────────────────────────────────────────────────────────

func TestSuccessRateRule_SelectsHighestSuccessRate(t *testing.T) {
	rule := &rules.SuccessRateRule{}
	low := fixtures.Gateway("gw_low", fixtures.WithSuccessRate(70))
	high := fixtures.Gateway("gw_high", fixtures.WithSuccessRate(95))

	merchant := fixtures.Merchant("m1", models.StrategySuccessRate, "")
	ctx := makeCtx(merchant, ptrs(low, high), models.PaymentMethodUPI, 100)

	done, err := rule.Evaluate(ctx)
	if err != nil || !done {
		t.Fatalf("expected done=true, err=nil; got done=%v err=%v", done, err)
	}
	if ctx.Result.SelectedGateway.ID != "gw_high" {
		t.Errorf("expected gw_high, got %s", ctx.Result.SelectedGateway.ID)
	}
	if ctx.Result.Reason != models.ReasonHighestSuccessRate {
		t.Errorf("expected HIGHEST_SUCCESS_RATE reason")
	}
}

func TestSuccessRateRule_SkipsWhenStrategyIsNotSuccessRate(t *testing.T) {
	rule := &rules.SuccessRateRule{}
	merchant := fixtures.Merchant("m1", models.StrategyLowestLatency, "")
	ctx := makeCtx(merchant, ptrs(fixtures.Gateway("gw1")), models.PaymentMethodUPI, 100)

	done, _ := rule.Evaluate(ctx)
	if done {
		t.Fatal("SuccessRateRule should skip when strategy != success_rate")
	}
}

// ── LowestLatencyRule ─────────────────────────────────────────────────────────

func TestLowestLatencyRule_SelectsLowestLatency(t *testing.T) {
	rule := &rules.LowestLatencyRule{}
	slow := fixtures.Gateway("gw_slow", fixtures.WithLatency(300))
	fast := fixtures.Gateway("gw_fast", fixtures.WithLatency(80))

	merchant := fixtures.Merchant("m1", models.StrategyLowestLatency, "")
	ctx := makeCtx(merchant, ptrs(slow, fast), models.PaymentMethodUPI, 100)

	done, err := rule.Evaluate(ctx)
	if err != nil || !done {
		t.Fatalf("expected done=true, got done=%v err=%v", done, err)
	}
	if ctx.Result.SelectedGateway.ID != "gw_fast" {
		t.Errorf("expected gw_fast, got %s", ctx.Result.SelectedGateway.ID)
	}
	if ctx.Result.Reason != models.ReasonLowestLatency {
		t.Errorf("expected LOWEST_LATENCY reason")
	}
}

// ── FallbackRule ──────────────────────────────────────────────────────────────

func TestFallbackRule_SelectsFirstCandidate(t *testing.T) {
	rule := &rules.FallbackRule{}
	gw1 := fixtures.Gateway("gw1", fixtures.WithPriority(1))
	gw2 := fixtures.Gateway("gw2", fixtures.WithPriority(2))

	merchant := fixtures.Merchant("m1", models.StrategyRoundRobin, "")
	ctx := makeCtx(merchant, ptrs(gw1, gw2), models.PaymentMethodUPI, 100)

	done, err := rule.Evaluate(ctx)
	if err != nil || !done {
		t.Fatalf("expected done=true, got done=%v err=%v", done, err)
	}
	if ctx.Result.SelectedGateway.ID != "gw1" {
		t.Errorf("expected gw1 (first candidate), got %s", ctx.Result.SelectedGateway.ID)
	}
	if ctx.Result.Reason != models.ReasonFallback {
		t.Errorf("expected FALLBACK reason")
	}
}

func TestFallbackRule_NoCandidates_ReturnsFalse(t *testing.T) {
	rule := &rules.FallbackRule{}
	merchant := fixtures.Merchant("m1", models.StrategySuccessRate, "")
	ctx := makeCtx(merchant, ptrs(), models.PaymentMethodUPI, 100)

	done, err := rule.Evaluate(ctx)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if done {
		t.Fatal("FallbackRule with empty candidates should return done=false")
	}
}

func TestFallbackRule_SkipsWhenAlreadySelected(t *testing.T) {
	rule := &rules.FallbackRule{}
	already := fixtures.Gateway("gw_already")
	merchant := fixtures.Merchant("m1", models.StrategySuccessRate, "")
	ctx := makeCtx(merchant, ptrs(fixtures.Gateway("gw_other")), models.PaymentMethodUPI, 100)
	ctx.Result.SelectedGateway = already // simulate prior rule made a selection

	done, _ := rule.Evaluate(ctx)
	if !done {
		t.Fatal("FallbackRule should return done=true when gateway already selected")
	}
	if ctx.Result.SelectedGateway.ID != "gw_already" {
		t.Fatal("FallbackRule must not overwrite an existing selection")
	}
}
