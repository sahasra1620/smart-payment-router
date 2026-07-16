package repositories

import (
	"context"
	"fmt"

	"github.com/SPR/smart-payment-router/internal/models"
	"gorm.io/gorm"
)

// RoutingHistoryRepository defines the data-access contract for routing history.
type RoutingHistoryRepository interface {
	Create(ctx context.Context, entry *models.RoutingHistory) error
	GetByPaymentID(ctx context.Context, paymentID string) (*models.RoutingHistory, error)
	List(ctx context.Context, limit, offset int) ([]models.RoutingHistory, int64, error)
	GetByMerchantID(ctx context.Context, merchantID string, limit, offset int) ([]models.RoutingHistory, int64, error)
}

type routingHistoryRepository struct {
	db *gorm.DB
}

// NewRoutingHistoryRepository returns a GORM-backed RoutingHistoryRepository.
func NewRoutingHistoryRepository(db *gorm.DB) RoutingHistoryRepository {
	return &routingHistoryRepository{db: db}
}

func (r *routingHistoryRepository) Create(ctx context.Context, entry *models.RoutingHistory) error {
	if err := r.db.WithContext(ctx).Create(entry).Error; err != nil {
		return fmt.Errorf("routing history Create: %w", err)
	}
	return nil
}

func (r *routingHistoryRepository) GetByPaymentID(ctx context.Context, paymentID string) (*models.RoutingHistory, error) {
	var entry models.RoutingHistory
	err := r.db.WithContext(ctx).
		Where("payment_id = ?", paymentID).
		Order("created_at DESC").
		First(&entry).Error
	if err != nil {
		return nil, fmt.Errorf("routing history GetByPaymentID: %w", err)
	}
	return &entry, nil
}

func (r *routingHistoryRepository) List(ctx context.Context, limit, offset int) ([]models.RoutingHistory, int64, error) {
	var entries []models.RoutingHistory
	var total int64

	if err := r.db.WithContext(ctx).Model(&models.RoutingHistory{}).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("routing history List count: %w", err)
	}

	if err := r.db.WithContext(ctx).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&entries).Error; err != nil {
		return nil, 0, fmt.Errorf("routing history List: %w", err)
	}

	return entries, total, nil
}

func (r *routingHistoryRepository) GetByMerchantID(ctx context.Context, merchantID string, limit, offset int) ([]models.RoutingHistory, int64, error) {
	var entries []models.RoutingHistory
	var total int64

	q := r.db.WithContext(ctx).Model(&models.RoutingHistory{}).Where("merchant_id = ?", merchantID)

	if err := q.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("routing history GetByMerchantID count: %w", err)
	}

	if err := q.Order("created_at DESC").Limit(limit).Offset(offset).Find(&entries).Error; err != nil {
		return nil, 0, fmt.Errorf("routing history GetByMerchantID: %w", err)
	}

	return entries, total, nil
}
