package router

import (
	"github.com/SPR/smart-payment-router/internal/models"
)

// RoutingRequest is the input to the routing engine.
type RoutingRequest struct {
	PaymentID     string
	MerchantID    string
	Amount        float64
	PaymentMethod models.PaymentMethod
}

// RoutingResult is the output of the routing engine after all rules are evaluated.
type RoutingResult struct {
	SelectedGateway *models.Gateway
	FallbackGateway *models.Gateway // populated when a fallback was used
	Reason          models.RoutingReason
	RetryCount      int
	LatencyMS       float64
	Status          models.RoutingStatus
	ErrorMessage    string
}

// Rule is the interface every routing rule must implement.
// Evaluate may mutate ctx to influence subsequent rules.
type Rule interface {
	// Name returns a human-readable rule identifier used in logs.
	Name() string
	// Evaluate inspects the context and either selects a gateway (done=true)
	// or filters candidates and returns done=false to continue the chain.
	Evaluate(ctx *RuleContext) (done bool, err error)
}

// RuleContext carries mutable state through the rule chain.
type RuleContext struct {
	Request    RoutingRequest
	Merchant   *models.Merchant
	Candidates []*models.Gateway // narrows with each rule
	Result     *RoutingResult
	// LatencyThresholdMS comes from application config.
	LatencyThresholdMS float64
}
