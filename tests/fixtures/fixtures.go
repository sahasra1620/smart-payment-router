package fixtures

import "github.com/SPR/smart-payment-router/internal/models"

// Gateway returns a fully operational gateway suitable for tests.
func Gateway(id string, opts ...func(*models.Gateway)) *models.Gateway {
	gw := &models.Gateway{
		ID:                 id,
		Name:               "Test Gateway " + id,
		Status:             models.GatewayStatusUp,
		Priority:           1,
		SuccessRate:        95.0,
		FailureRate:        5.0,
		AverageLatency:     100.0,
		SupportsUPI:        true,
		SupportsCards:      true,
		SupportsNetBanking: true,
		MaximumAmount:      1000000,
		MinimumAmount:      1,
	}
	for _, o := range opts {
		o(gw)
	}
	return gw
}

func WithStatus(s models.GatewayStatus) func(*models.Gateway) {
	return func(g *models.Gateway) { g.Status = s }
}

func WithLatency(ms float64) func(*models.Gateway) {
	return func(g *models.Gateway) { g.AverageLatency = ms }
}

func WithSuccessRate(r float64) func(*models.Gateway) {
	return func(g *models.Gateway) { g.SuccessRate = r }
}

func WithMaxAmount(max float64) func(*models.Gateway) {
	return func(g *models.Gateway) { g.MaximumAmount = max }
}

func WithUPI(v bool) func(*models.Gateway) {
	return func(g *models.Gateway) { g.SupportsUPI = v }
}

func WithPriority(p int) func(*models.Gateway) {
	return func(g *models.Gateway) { g.Priority = p }
}

// Merchant returns a merchant with the given strategy.
func Merchant(id string, strategy models.RoutingStrategy, preferred string) *models.Merchant {
	return &models.Merchant{
		ID:               id,
		Name:             "Test Merchant " + id,
		PreferredGateway: preferred,
		RoutingStrategy:  strategy,
		RetryCount:       1,
		Active:           true,
	}
}
