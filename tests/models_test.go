package tests

import (
	"testing"

	"github.com/SPR/smart-payment-router/internal/models"
	"github.com/SPR/smart-payment-router/tests/fixtures"
)

func TestGateway_SupportsMethod(t *testing.T) {
	cases := []struct {
		name    string
		gateway *models.Gateway
		method  models.PaymentMethod
		want    bool
	}{
		{"UPI supported",     fixtures.Gateway("gw", fixtures.WithUPI(true)),  models.PaymentMethodUPI,        true},
		{"UPI not supported", fixtures.Gateway("gw", fixtures.WithUPI(false)), models.PaymentMethodUPI,        false},
		{"Card supported",    fixtures.Gateway("gw"),                          models.PaymentMethodCard,       true},
		{"NetBanking",        fixtures.Gateway("gw"),                          models.PaymentMethodNetBanking, true},
		{"Unknown method",    fixtures.Gateway("gw"),                          models.PaymentMethod("WALLET"), false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.gateway.SupportsMethod(tc.method)
			if got != tc.want {
				t.Errorf("SupportsMethod(%s) = %v, want %v", tc.method, got, tc.want)
			}
		})
	}
}

func TestGateway_IsAvailable(t *testing.T) {
	cases := []struct {
		status models.GatewayStatus
		want   bool
	}{
		{models.GatewayStatusUp,       true},
		{models.GatewayStatusDegraded, true},
		{models.GatewayStatusDown,     false},
	}

	for _, tc := range cases {
		gw := fixtures.Gateway("gw", fixtures.WithStatus(tc.status))
		if got := gw.IsAvailable(); got != tc.want {
			t.Errorf("IsAvailable() with status %s = %v, want %v", tc.status, got, tc.want)
		}
	}
}
