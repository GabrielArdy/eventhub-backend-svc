package usecase

import (
	"context"

	"github.com/eventhub-id/eventhub-backend/services/payment-service/internal/port"
)

// HoldPayoutUseCase implements FR-ADM-003/BR-PAY-007 — Admin-only (role
// enforced by the Gateway, this service has no notion of caller identity,
// same convention as GetPlatformStatsUseCase). Resolves the event's real
// ScheduledAt via event-service rather than leaving a zero-value
// placeholder, so a payout later released without ever being paid still
// has a meaningful D+7 date.
type HoldPayoutUseCase struct {
	payouts port.PayoutRepository
	events  port.EventServiceClient
}

func NewHoldPayoutUseCase(payouts port.PayoutRepository, events port.EventServiceClient) *HoldPayoutUseCase {
	return &HoldPayoutUseCase{payouts: payouts, events: events}
}

func (uc *HoldPayoutUseCase) Execute(ctx context.Context, eventID string) error {
	info, err := uc.events.GetEvent(ctx, eventID)
	if err != nil {
		return err
	}
	return uc.payouts.Hold(ctx, eventID, info.OrgID, info.EndAt.Add(PayoutHoldWindow))
}
