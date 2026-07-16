package mocks

import (
	"context"

	"github.com/SPR/smart-payment-router/internal/models"
	"github.com/SPR/smart-payment-router/internal/repositories"
)

// MockMerchantRepository is a test double for repositories.MerchantRepository.
type MockMerchantRepository struct {
	GetByIDFn func(ctx context.Context, id string) (*models.Merchant, error)
	UpdateFn  func(ctx context.Context, merchant *models.Merchant) error
	ListFn    func(ctx context.Context) ([]models.Merchant, error)
}

func (m *MockMerchantRepository) GetByID(ctx context.Context, id string) (*models.Merchant, error) {
	if m.GetByIDFn != nil {
		return m.GetByIDFn(ctx, id)
	}
	return nil, repositories.ErrMerchantNotFound
}

func (m *MockMerchantRepository) Update(ctx context.Context, merchant *models.Merchant) error {
	if m.UpdateFn != nil {
		return m.UpdateFn(ctx, merchant)
	}
	return nil
}

func (m *MockMerchantRepository) List(ctx context.Context) ([]models.Merchant, error) {
	if m.ListFn != nil {
		return m.ListFn(ctx)
	}
	return nil, nil
}
