package mocks

import (
	"context"

	"github.com/SPR/smart-payment-router/internal/models"
)

// MockRoutingHistoryRepository is a test double for repositories.RoutingHistoryRepository.
type MockRoutingHistoryRepository struct {
	CreateFn           func(ctx context.Context, entry *models.RoutingHistory) error
	GetByPaymentIDFn   func(ctx context.Context, paymentID string) (*models.RoutingHistory, error)
	ListFn             func(ctx context.Context, limit, offset int) ([]models.RoutingHistory, int64, error)
	GetByMerchantIDFn  func(ctx context.Context, merchantID string, limit, offset int) ([]models.RoutingHistory, int64, error)

	// Captured is populated when CreateFn is nil — lets tests assert on persisted data.
	Captured *models.RoutingHistory
}

func (m *MockRoutingHistoryRepository) Create(ctx context.Context, entry *models.RoutingHistory) error {
	if m.CreateFn != nil {
		return m.CreateFn(ctx, entry)
	}
	m.Captured = entry
	return nil
}

func (m *MockRoutingHistoryRepository) GetByPaymentID(ctx context.Context, paymentID string) (*models.RoutingHistory, error) {
	if m.GetByPaymentIDFn != nil {
		return m.GetByPaymentIDFn(ctx, paymentID)
	}
	return nil, nil
}

func (m *MockRoutingHistoryRepository) List(ctx context.Context, limit, offset int) ([]models.RoutingHistory, int64, error) {
	if m.ListFn != nil {
		return m.ListFn(ctx, limit, offset)
	}
	return nil, 0, nil
}

func (m *MockRoutingHistoryRepository) GetByMerchantID(ctx context.Context, merchantID string, limit, offset int) ([]models.RoutingHistory, int64, error) {
	if m.GetByMerchantIDFn != nil {
		return m.GetByMerchantIDFn(ctx, merchantID, limit, offset)
	}
	return nil, 0, nil
}
