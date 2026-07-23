package usecase

import (
	"context"

	"github.com/eventhub-id/eventhub-backend/services/payment-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/payment-service/internal/port"
)

type ListPayoutsUseCase struct {
	payouts port.PayoutRepository
}

func NewListPayoutsUseCase(payouts port.PayoutRepository) *ListPayoutsUseCase {
	return &ListPayoutsUseCase{payouts: payouts}
}

// Execute lists an org's own payouts, one row per event (FR-PAY-009).
// page is 1-indexed; perPage defaults to 20 if not positive.
func (uc *ListPayoutsUseCase) Execute(ctx context.Context, orgID string, page, perPage int) ([]*domain.Payout, int64, error) {
	if perPage <= 0 {
		perPage = 20
	}
	if page <= 0 {
		page = 1
	}
	offset := (page - 1) * perPage
	return uc.payouts.ListByOrgID(ctx, orgID, perPage, offset)
}
