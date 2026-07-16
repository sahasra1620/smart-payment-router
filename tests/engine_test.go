package tests

import (
	"context"
	"errors"
	"testing"

	"github.com/SPR/smart-payment-router/internal/models"
	"github.com/SPR/smart-payment-router/internal/repositories"
	"github.com/SPR/smart-payment-router/internal/router"
	"github.com/SPR/smart-payment-router/tests/fixtures"
	"github.com/SPR/smart-payment-router/tests/mocks"
)

func buildEngine(merchant *models.Merchant, gateways []models.Gateway) *router.Engine {
	merchantRepo := &mocks.MockMerchantRepository{
		GetByIDFn: func(_ context.Context, _ string) (*models.Merchant, error) {
			return merchant, nil
		},
	}
	gatewayRepo := &mocks.MockGatewayRepository{
		ListActiveFn: func(_ context.Context) ([]models.Gateway, error) {
			return gateways, nil
		},
	}
	return router.BuildEngine(merchantRepo, gatewayRepo, 300)
}

// ── preferred gateway ─────────────────────────────────────────────────────────

func TestEngine_PreferredGateway_Selected(t *testing.T) {
	merchant := fixtures.Merchant("m1", models.StrategyPreferred, "gw_alpha")
	gateways := []models.Gateway{
		*fixtures.Gateway("gw_alpha"),
		*fixtures.Gateway("gw_beta"),
	}

	eng := buildEngine(merchant, gateways)
	result, err := eng.Route(context.Background(), router.RoutingRequest{
		PaymentID: "pay_001", MerchantID: "m1", Amount: 100, PaymentMethod: models.PaymentMethodUPI,
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.SelectedGateway.ID != "gw_alpha" {
		t.Errorf("expected gw_alpha, got %s", result.SelectedGateway.ID)
	}
	if result.Reason != models.ReasonPreferredGateway {
		t.Errorf("expected PREFERRED_GATEWAY, got %s", result.Reason)
	}
}

func TestEngine_PreferredGateway_Down_FallsToSuccessRate(t *testing.T) {
	merchant := fixtures.Merchant("m1", models.StrategySuccessRate, "gw_down")
	gateways := []models.Gateway{
		*fixtures.Gateway("gw_down", fixtures.WithStatus(models.GatewayStatusDown)),
		*fixtures.Gateway("gw_best", fixtures.WithSuccessRate(98)),
		*fixtures.Gateway("gw_ok", fixtures.WithSuccessRate(80)),
	}

	eng := buildEngine(merchant, gateways)
	result, err := eng.Route(context.Background(), router.RoutingRequest{
		PaymentID: "pay_002", MerchantID: "m1", Amount: 100, PaymentMethod: models.PaymentMethodUPI,
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.SelectedGateway.ID != "gw_best" {
		t.Errorf("expected gw_best (highest success rate), got %s", result.SelectedGateway.ID)
	}
}

// ── gateway down ──────────────────────────────────────────────────────────────

func TestEngine_AllGatewaysDown_ReturnsNoGatewayAvailable(t *testing.T) {
	merchant := fixtures.Merchant("m1", models.StrategySuccessRate, "")
	gateways := []models.Gateway{
		*fixtures.Gateway("gw1", fixtures.WithStatus(models.GatewayStatusDown)),
		*fixtures.Gateway("gw2", fixtures.WithStatus(models.GatewayStatusDown)),
	}

	eng := buildEngine(merchant, gateways)
	_, err := eng.Route(context.Background(), router.RoutingRequest{
		PaymentID: "pay_003", MerchantID: "m1", Amount: 100, PaymentMethod: models.PaymentMethodUPI,
	})

	if !errors.Is(err, router.ErrNoGatewayAvailable) {
		t.Errorf("expected ErrNoGatewayAvailable, got %v", err)
	}
}

// ── unsupported payment method ────────────────────────────────────────────────

func TestEngine_UnsupportedPaymentMethod_NoGatewayAvailable(t *testing.T) {
	merchant := fixtures.Merchant("m1", models.StrategySuccessRate, "")
	gateways := []models.Gateway{
		*fixtures.Gateway("gw1", fixtures.WithUPI(false)),
		*fixtures.Gateway("gw2", fixtures.WithUPI(false)),
	}

	eng := buildEngine(merchant, gateways)
	_, err := eng.Route(context.Background(), router.RoutingRequest{
		PaymentID: "pay_004", MerchantID: "m1", Amount: 100, PaymentMethod: models.PaymentMethodUPI,
	})

	if !errors.Is(err, router.ErrNoGatewayAvailable) {
		t.Errorf("expected ErrNoGatewayAvailable, got %v", err)
	}
}

// ── high amount ───────────────────────────────────────────────────────────────

func TestEngine_HighAmount_FiltersGatewayBelowLimit(t *testing.T) {
	merchant := fixtures.Merchant("m1", models.StrategySuccessRate, "")
	gateways := []models.Gateway{
		*fixtures.Gateway("gw_small", fixtures.WithMaxAmount(1000)),
		*fixtures.Gateway("gw_large", fixtures.WithMaxAmount(999999)),
	}

	eng := buildEngine(merchant, gateways)
	result, err := eng.Route(context.Background(), router.RoutingRequest{
		PaymentID: "pay_005", MerchantID: "m1", Amount: 50000, PaymentMethod: models.PaymentMethodUPI,
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.SelectedGateway.ID != "gw_large" {
		t.Errorf("expected gw_large, got %s", result.SelectedGateway.ID)
	}
}

// ── latency rule ──────────────────────────────────────────────────────────────

func TestEngine_LatencyRule_FiltersSlowGateway(t *testing.T) {
	merchant := fixtures.Merchant("m1", models.StrategySuccessRate, "")
	gateways := []models.Gateway{
		*fixtures.Gateway("gw_fast", fixtures.WithLatency(80), fixtures.WithSuccessRate(80)),
		*fixtures.Gateway("gw_slow", fixtures.WithLatency(500), fixtures.WithSuccessRate(99)),
	}

	eng := buildEngine(merchant, gateways)
	result, err := eng.Route(context.Background(), router.RoutingRequest{
		PaymentID: "pay_006", MerchantID: "m1", Amount: 100, PaymentMethod: models.PaymentMethodUPI,
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// gw_slow has higher success rate but exceeds latency threshold — gw_fast should win.
	if result.SelectedGateway.ID != "gw_fast" {
		t.Errorf("expected gw_fast (latency filter), got %s", result.SelectedGateway.ID)
	}
}

// ── merchant configuration ────────────────────────────────────────────────────

func TestEngine_InactiveMerchant_ReturnsError(t *testing.T) {
	merchant := fixtures.Merchant("m1", models.StrategySuccessRate, "")
	merchant.Active = false

	merchantRepo := &mocks.MockMerchantRepository{
		GetByIDFn: func(_ context.Context, _ string) (*models.Merchant, error) {
			return merchant, nil
		},
	}
	gatewayRepo := &mocks.MockGatewayRepository{}
	eng := router.BuildEngine(merchantRepo, gatewayRepo, 300)

	_, err := eng.Route(context.Background(), router.RoutingRequest{
		PaymentID: "pay_007", MerchantID: "m1", Amount: 100, PaymentMethod: models.PaymentMethodUPI,
	})
	if err == nil {
		t.Fatal("expected error for inactive merchant")
	}
}

func TestEngine_MerchantNotFound_ReturnsError(t *testing.T) {
	merchantRepo := &mocks.MockMerchantRepository{
		GetByIDFn: func(_ context.Context, _ string) (*models.Merchant, error) {
			return nil, repositories.ErrMerchantNotFound
		},
	}
	gatewayRepo := &mocks.MockGatewayRepository{}
	eng := router.BuildEngine(merchantRepo, gatewayRepo, 300)

	_, err := eng.Route(context.Background(), router.RoutingRequest{
		PaymentID: "pay_008", MerchantID: "ghost", Amount: 100, PaymentMethod: models.PaymentMethodUPI,
	})
	if err == nil {
		t.Fatal("expected error for non-existent merchant")
	}
}

// ── lowest latency strategy ───────────────────────────────────────────────────

func TestEngine_LowestLatencyStrategy(t *testing.T) {
	merchant := fixtures.Merchant("m1", models.StrategyLowestLatency, "")
	gateways := []models.Gateway{
		*fixtures.Gateway("gw_a", fixtures.WithLatency(200)),
		*fixtures.Gateway("gw_b", fixtures.WithLatency(80)),
		*fixtures.Gateway("gw_c", fixtures.WithLatency(150)),
	}

	eng := buildEngine(merchant, gateways)
	result, err := eng.Route(context.Background(), router.RoutingRequest{
		PaymentID: "pay_009", MerchantID: "m1", Amount: 100, PaymentMethod: models.PaymentMethodUPI,
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.SelectedGateway.ID != "gw_b" {
		t.Errorf("expected gw_b (lowest latency), got %s", result.SelectedGateway.ID)
	}
}
