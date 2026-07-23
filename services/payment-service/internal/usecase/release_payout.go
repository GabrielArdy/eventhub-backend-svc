package usecase

import (
	"context"

	"github.com/eventhub-id/eventhub-backend/services/payment-service/internal/port"
)

// ReleasePayoutUseCase implements FR-ADM-003/BR-PAY-007 — Admin releases
// a payout back to PENDING once a dispute resolves, making it eligible
// for the next sweep pass again. Admin-only, role enforced by the
// Gateway.
type ReleasePayoutUseCase struct {
	payouts port.PayoutRepository
}

func NewReleasePayoutUseCase(payouts port.PayoutRepository) *ReleasePayoutUseCase {
	return &ReleasePayoutUseCase{payouts: payouts}
}

func (uc *ReleasePayoutUseCase) Execute(ctx context.Context, eventID string) error {
	return uc.payouts.Release(ctx, eventID)
}
