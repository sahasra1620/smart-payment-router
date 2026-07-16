package models

import (
	"time"

	"gorm.io/gorm"
)

// RoutingStrategy defines how a merchant's payments are routed.
type RoutingStrategy string

const (
	StrategyPreferred   RoutingStrategy = "preferred"   // Always try preferred gateway first
	StrategySuccessRate RoutingStrategy = "success_rate" // Route to highest success rate gateway
	StrategyLowestLatency RoutingStrategy = "lowest_latency" // Route to lowest latency gateway
	StrategyRoundRobin  RoutingStrategy = "round_robin"  // Round-robin across active gateways
)

// Merchant represents a business entity that sends payment requests.
type Merchant struct {
	ID               string          `gorm:"type:varchar(50);primaryKey"                    json:"id"`
	Name             string          `gorm:"type:varchar(255);not null"                     json:"name"`
	PreferredGateway string          `gorm:"type:varchar(50);default:''"                    json:"preferred_gateway"`
	RoutingStrategy  RoutingStrategy `gorm:"type:varchar(50);not null;default:'success_rate'" json:"routing_strategy"`
	RetryCount       int             `gorm:"not null;default:1"                             json:"retry_count"`
	Active           bool            `gorm:"not null;default:true"                          json:"active"`
	CreatedAt        time.Time       `                                                      json:"created_at"`
	UpdatedAt        time.Time       `                                                      json:"updated_at"`
	DeletedAt        gorm.DeletedAt  `gorm:"index"                                          json:"-"`
}

func (Merchant) TableName() string { return "merchants" }
