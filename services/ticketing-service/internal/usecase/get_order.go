package usecase

import (
	"context"

	apperrors "github.com/eventhub-id/eventhub-backend/pkg/errors"
	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal/port"
)

type GetOrderUseCase struct {
	orders port.OrderRepository
}

func NewGetOrderUseCase(orders port.OrderRepository) *GetOrderUseCase {
	return &GetOrderUseCase{orders: orders}
}

func (uc *GetOrderUseCase) Execute(ctx context.Context, id, userID string) (*domain.Order, error) {
	order, err := uc.orders.FindByID(ctx, domain.OrderID(id))
	if err != nil {
		return nil, err
	}
	if order.UserID != userID {
		return nil, apperrors.ErrUnauthorized
	}
	return order, nil
}
