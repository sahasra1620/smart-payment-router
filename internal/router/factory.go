package router

import (
	"github.com/SPR/smart-payment-router/internal/repositories"
	"github.com/SPR/smart-payment-router/internal/router/rules"
)

// BuildEngine constructs the routing engine with the canonical rule chain.
//
// Rule execution order:
//  1. GatewayDownRule    — filter: remove DOWN gateways
//  2. PaymentMethodRule  — filter: remove unsupported payment method
//  3. AmountLimitRule    — filter: remove gateways outside amount range
//  4. LatencyRule        — filter: remove high-latency gateways (preserves last gateway)
//  5. PreferredGatewayRule — selector: merchant preferred gateway
//  6. SuccessRateRule    — selector: highest success rate (strategy=success_rate)
//  7. LowestLatencyRule  — selector: lowest latency (strategy=lowest_latency)
//  8. FallbackRule       — selector: pick first candidate by priority
func BuildEngine(
	merchantRepo repositories.MerchantRepository,
	gatewayRepo repositories.GatewayRepository,
	latencyThresholdMS float64,
) *Engine {
	chain := []Rule{
		&rules.GatewayDownRule{},
		&rules.PaymentMethodRule{},
		&rules.AmountLimitRule{},
		&rules.LatencyRule{},
		&rules.PreferredGatewayRule{},
		&rules.SuccessRateRule{},
		&rules.LowestLatencyRule{},
		&rules.FallbackRule{},
	}

	return NewEngine(merchantRepo, gatewayRepo, chain, latencyThresholdMS)
}
