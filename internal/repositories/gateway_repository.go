package repositories

import (
	"context"
	"errors"
	"fmt"

	"github.com/SPR/smart-payment-router/internal/models"
	"gorm.io/gorm"
)

// ErrGatewayNotFound is returned when no gateway matches the given ID.
var ErrGatewayNotFound = errors.New("gateway not found")

// GatewayRepository defines the data-access contract for gateways.
type GatewayRepository interface {
	GetByID(ctx context.Context, id string) (*models.Gateway, error)
	ListActive(ctx context.Context) ([]models.Gateway, error)
	ListAll(ctx context.Context) ([]models.Gateway, error)
	UpdateStatus(ctx context.Context, id string, status models.GatewayStatus) error
	UpdateHealth(ctx context.Context, gateway *models.Gateway) error
}

type gatewayRepository struct {
	db *gorm.DB
}

// NewGatewayRepository returns a GORM-backed GatewayRepository.
func NewGatewayRepository(db *gorm.DB) GatewayRepository {
	return &gatewayRepository{db: db}
}

func (r *gatewayRepository) GetByID(ctx context.Context, id string) (*models.Gateway, error) {
	var gw models.Gateway
	err := r.db.WithContext(ctx).Where("id = ? AND deleted_at IS NULL", id).First(&gw).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrGatewayNotFound
		}
		return nil, fmt.Errorf("gateway GetByID: %w", err)
	}
	return &gw, nil
}

// ListActive returns all gateways that are not DOWN, ordered by priority.
func (r *gatewayRepository) ListActive(ctx context.Context) ([]models.Gateway, error) {
	var gateways []models.Gateway
	err := r.db.WithContext(ctx).
		Where("status != ? AND deleted_at IS NULL", models.GatewayStatusDown).
		Order("priority ASC").
		Find(&gateways).Error
	if err != nil {
		return nil, fmt.Errorf("gateway ListActive: %w", err)
	}
	return gateways, nil
}

func (r *gatewayRepository) ListAll(ctx context.Context) ([]models.Gateway, error) {
	var gateways []models.Gateway
	if err := r.db.WithContext(ctx).Where("deleted_at IS NULL").Order("priority ASC").Find(&gateways).Error; err != nil {
		return nil, fmt.Errorf("gateway ListAll: %w", err)
	}
	return gateways, nil
}

func (r *gatewayRepository) UpdateStatus(ctx context.Context, id string, status models.GatewayStatus) error {
	result := r.db.WithContext(ctx).
		Model(&models.Gateway{}).
		Where("id = ?", id).
		Update("status", status)
	if result.Error != nil {
		return fmt.Errorf("gateway UpdateStatus: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrGatewayNotFound
	}
	return nil
}

// UpdateHealth persists updated health metrics (success rate, latency, etc.) atomically.
func (r *gatewayRepository) UpdateHealth(ctx context.Context, gateway *models.Gateway) error {
	err := r.db.WithContext(ctx).Model(gateway).Updates(map[string]interface{}{
		"success_rate":    gateway.SuccessRate,
		"failure_rate":    gateway.FailureRate,
		"average_latency": gateway.AverageLatency,
		"request_count":   gateway.RequestCount,
		"last_failure_at": gateway.LastFailureAt,
		"status":          gateway.Status,
	}).Error
	if err != nil {
		return fmt.Errorf("gateway UpdateHealth: %w", err)
	}
	return nil
}
