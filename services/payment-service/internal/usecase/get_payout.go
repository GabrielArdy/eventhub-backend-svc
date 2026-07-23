package usecase

import (
	"context"

	apperrors "github.com/eventhub-id/eventhub-backend/pkg/errors"
	"github.com/eventhub-id/eventhub-backend/services/payment-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/payment-service/internal/port"
)

// GetPayoutUseCase implements FR-PAY-007/FR-ADM-003's read path —
// organizer-scoped (org_id ownership), mirroring GetEventReportUseCase's
// pattern rather than an admin-only lookup.
type GetPayoutUseCase struct {
	payouts port.PayoutRepository
}

func NewGetPayoutUseCase(payouts port.PayoutRepository) *GetPayoutUseCase {
	return &GetPayoutUseCase{payouts: payouts}
}

func (uc *GetPayoutUseCase) Execute(ctx context.Context, eventID, orgID string) (*domain.Payout, error) {
	payout, err := uc.payouts.FindByEventID(ctx, eventID)
	if err != nil {
		return nil, err
	}
	if payout.OrgID != orgID {
		return nil, apperrors.ErrUnauthorized
	}
	return payout, nil
}
