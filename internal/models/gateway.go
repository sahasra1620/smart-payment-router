package models

import (
	"time"

	"gorm.io/gorm"
)

// GatewayStatus represents the operational state of a payment gateway.
type GatewayStatus string

const (
	GatewayStatusUp   GatewayStatus = "UP"
	GatewayStatusDown GatewayStatus = "DOWN"
	GatewayStatusDegraded GatewayStatus = "DEGRADED"
)

// Gateway represents a payment gateway that can process transactions.
type Gateway struct {
	ID              string        `gorm:"type:varchar(50);primaryKey"        json:"id"`
	Name            string        `gorm:"type:varchar(255);not null;uniqueIndex" json:"name"`
	Status          GatewayStatus `gorm:"type:varchar(20);not null;default:'UP'" json:"status"`
	Priority        int           `gorm:"not null;default:1"                 json:"priority"`
	SuccessRate     float64       `gorm:"type:decimal(5,2);not null;default:100.00" json:"success_rate"`
	FailureRate     float64       `gorm:"type:decimal(5,2);not null;default:0.00"   json:"failure_rate"`
	AverageLatency  float64       `gorm:"type:decimal(10,2);not null;default:0.00"  json:"average_latency_ms"`
	RequestCount    int64         `gorm:"not null;default:0"                 json:"request_count"`
	LastFailureAt   *time.Time    `gorm:"default:null"                       json:"last_failure_at"`
	SupportsUPI     bool          `gorm:"not null;default:true"              json:"supports_upi"`
	SupportsCards   bool          `gorm:"not null;default:true"              json:"supports_cards"`
	SupportsNetBanking bool       `gorm:"not null;default:true"              json:"supports_net_banking"`
	MaximumAmount   float64       `gorm:"type:decimal(12,2);not null;default:500000.00" json:"maximum_amount"`
	MinimumAmount   float64       `gorm:"type:decimal(12,2);not null;default:1.00"      json:"minimum_amount"`
	CreatedAt       time.Time     `                                           json:"created_at"`
	UpdatedAt       time.Time     `                                           json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index"                              json:"-"`
}

func (Gateway) TableName() string { return "gateways" }

// SupportsMethod checks whether this gateway supports the given payment method.
func (g *Gateway) SupportsMethod(method PaymentMethod) bool {
	switch method {
	case PaymentMethodUPI:
		return g.SupportsUPI
	case PaymentMethodCard:
		return g.SupportsCards
	case PaymentMethodNetBanking:
		return g.SupportsNetBanking
	default:
		return false
	}
}

// IsAvailable returns true when the gateway can accept new requests.
func (g *Gateway) IsAvailable() bool {
	return g.Status != GatewayStatusDown
}
