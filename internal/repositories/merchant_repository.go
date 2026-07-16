package repositories

import (
	"context"
	"errors"
	"fmt"

	"github.com/SPR/smart-payment-router/internal/models"
	"gorm.io/gorm"
)

// ErrMerchantNotFound is returned when no merchant matches the given ID.
var ErrMerchantNotFound = errors.New("merchant not found")

// MerchantRepository defines the data-access contract for merchants.
type MerchantRepository interface {
	GetByID(ctx context.Context, id string) (*models.Merchant, error)
	Update(ctx context.Context, merchant *models.Merchant) error
	List(ctx context.Context) ([]models.Merchant, error)
}

type merchantRepository struct {
	db *gorm.DB
}

// NewMerchantRepository returns a GORM-backed MerchantRepository.
func NewMerchantRepository(db *gorm.DB) MerchantRepository {
	return &merchantRepository{db: db}
}

func (r *merchantRepository) GetByID(ctx context.Context, id string) (*models.Merchant, error) {
	var merchant models.Merchant
	err := r.db.WithContext(ctx).Where("id = ? AND deleted_at IS NULL", id).First(&merchant).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrMerchantNotFound
		}
		return nil, fmt.Errorf("merchant GetByID: %w", err)
	}
	return &merchant, nil
}

func (r *merchantRepository) Update(ctx context.Context, merchant *models.Merchant) error {
	result := r.db.WithContext(ctx).Save(merchant)
	if result.Error != nil {
		return fmt.Errorf("merchant Update: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrMerchantNotFound
	}
	return nil
}

func (r *merchantRepository) List(ctx context.Context) ([]models.Merchant, error) {
	var merchants []models.Merchant
	if err := r.db.WithContext(ctx).Where("deleted_at IS NULL").Order("name ASC").Find(&merchants).Error; err != nil {
		return nil, fmt.Errorf("merchant List: %w", err)
	}
	return merchants, nil
}
