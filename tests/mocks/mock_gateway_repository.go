package mocks

import (
	"context"

	"github.com/SPR/smart-payment-router/internal/models"
	"github.com/SPR/smart-payment-router/internal/repositories"
)

// MockGatewayRepository is a test double for repositories.GatewayRepository.
type MockGatewayRepository struct {
	GetByIDFn      func(ctx context.Context, id string) (*models.Gateway, error)
	ListActiveFn   func(ctx context.Context) ([]models.Gateway, error)
	ListAllFn      func(ctx context.Context) ([]models.Gateway, error)
	UpdateStatusFn func(ctx context.Context, id string, status models.GatewayStatus) error
	UpdateHealthFn func(ctx context.Context, gateway *models.Gateway) error
}

func (m *MockGatewayRepository) GetByID(ctx context.Context, id string) (*models.Gateway, error) {
	if m.GetByIDFn != nil {
		return m.GetByIDFn(ctx, id)
	}
	return nil, repositories.ErrGatewayNotFound
}

func (m *MockGatewayRepository) ListActive(ctx context.Context) ([]models.Gateway, error) {
	if m.ListActiveFn != nil {
		return m.ListActiveFn(ctx)
	}
	return nil, nil
}

func (m *MockGatewayRepository) ListAll(ctx context.Context) ([]models.Gateway, error) {
	if m.ListAllFn != nil {
		return m.ListAllFn(ctx)
	}
	return nil, nil
}

func (m *MockGatewayRepository) UpdateStatus(ctx context.Context, id string, status models.GatewayStatus) error {
	if m.UpdateStatusFn != nil {
		return m.UpdateStatusFn(ctx, id, status)
	}
	return nil
}

func (m *MockGatewayRepository) UpdateHealth(ctx context.Context, gateway *models.Gateway) error {
	if m.UpdateHealthFn != nil {
		return m.UpdateHealthFn(ctx, gateway)
	}
	return nil
}
