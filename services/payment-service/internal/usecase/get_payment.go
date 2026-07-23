package usecase

import (
	"context"

	apperrors "github.com/eventhub-id/eventhub-backend/pkg/errors"
	"github.com/eventhub-id/eventhub-backend/services/payment-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/payment-service/internal/port"
)

type GetPaymentUseCase struct {
	payments port.PaymentRepository
}

func NewGetPaymentUseCase(payments port.PaymentRepository) *GetPaymentUseCase {
	return &GetPaymentUseCase{payments: payments}
}

func (uc *GetPaymentUseCase) Execute(ctx context.Context, id, userID string) (*domain.Payment, error) {
	payment, err := uc.payments.FindByID(ctx, domain.PaymentID(id))
	if err != nil {
		return nil, err
	}
	if payment.UserID != userID {
		return nil, apperrors.ErrUnauthorized
	}
	return payment, nil
}
