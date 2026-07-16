package models

import "time"

// PaymentMethod enumerates supported payment types.
type PaymentMethod string

const (
	PaymentMethodUPI        PaymentMethod = "UPI"
	PaymentMethodCard       PaymentMethod = "CARD"
	PaymentMethodNetBanking PaymentMethod = "NET_BANKING"
)

// RoutingStatus represents the outcome of a routing decision.
type RoutingStatus string

const (
	RoutingStatusSuccess RoutingStatus = "SUCCESS"
	RoutingStatusFailed  RoutingStatus = "FAILED"
	RoutingStatusTimeout RoutingStatus = "TIMEOUT"
	RoutingStatusRetried RoutingStatus = "RETRIED"
)

// RoutingReason documents why a particular gateway was chosen.
type RoutingReason string

const (
	ReasonPreferredGateway  RoutingReason = "PREFERRED_GATEWAY"
	ReasonHighestSuccessRate RoutingReason = "HIGHEST_SUCCESS_RATE"
	ReasonLowestLatency     RoutingReason = "LOWEST_LATENCY"
	ReasonFallback          RoutingReason = "FALLBACK"
	ReasonRetrySuccess      RoutingReason = "RETRY_SUCCESS"
	ReasonRoundRobin        RoutingReason = "ROUND_ROBIN"
)

// RoutingHistory is an immutable audit record of every routing decision.
type RoutingHistory struct {
	ID              uint          `gorm:"primaryKey;autoIncrement"           json:"id"`
	PaymentID       string        `gorm:"type:varchar(100);not null;index"   json:"payment_id"`
	MerchantID      string        `gorm:"type:varchar(50);not null;index"    json:"merchant_id"`
	Amount          float64       `gorm:"type:decimal(12,2);not null"        json:"amount"`
	PaymentMethod   PaymentMethod `gorm:"type:varchar(20);not null"          json:"payment_method"`
	SelectedGateway string        `gorm:"type:varchar(50);not null"          json:"selected_gateway"`
	FallbackGateway string        `gorm:"type:varchar(50);default:''"        json:"fallback_gateway"`
	RoutingReason   RoutingReason `gorm:"type:varchar(50);not null"          json:"routing_reason"`
	RetryCount      int           `gorm:"not null;default:0"                 json:"retry_count"`
	LatencyMS       float64       `gorm:"type:decimal(10,2);not null;default:0" json:"latency_ms"`
	Status          RoutingStatus `gorm:"type:varchar(20);not null"          json:"status"`
	ErrorMessage    string        `gorm:"type:text;default:''"               json:"error_message,omitempty"`
	CreatedAt       time.Time     `gorm:"index"                              json:"created_at"`
}

func (RoutingHistory) TableName() string { return "routing_history" }
