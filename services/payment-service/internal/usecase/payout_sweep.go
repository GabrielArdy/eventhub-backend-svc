package usecase

import (
	"time"

	"context"

	"github.com/eventhub-id/eventhub-backend/services/payment-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/payment-service/internal/port"
)

// PayoutHoldWindow is the D+7 hold before an event's proceeds pay out
// (FR-PAY-007) — 7 days after the event's own EndAt, not after the
// sweep's own first sight of it.
const PayoutHoldWindow = 7 * 24 * time.Hour

// PayoutSweepUseCase is invoked periodically by a ticker in cmd/main.go —
// same durable-fallback pattern as ExpirePaymentsUseCase, standing in for
// a real payout-execution integration that doesn't exist in this stack
// (organizer bank transfer is out of scope, same simplification as the
// gateway-mocked-then-real Midtrans path). Creates a Payout row directly
// as PAID once eligible; no manual release/execute step.
type PayoutSweepUseCase struct {
	payouts  port.PayoutRepository
	payments port.PaymentRepository
	events   port.EventServiceClient
	pub      port.EventPublisher
	clock    port.Clock
}

func NewPayoutSweepUseCase(payouts port.PayoutRepository, payments port.PaymentRepository, events port.EventServiceClient, pub port.EventPublisher, clock port.Clock) *PayoutSweepUseCase {
	return &PayoutSweepUseCase{payouts: payouts, payments: payments, events: events, pub: pub, clock: clock}
}

// Execute finds candidate events (a still-PAID payment, no payout row
// yet), skips any not yet past EndAt+PayoutHoldWindow, and pays out the
// rest. Race handling: if BulkRefundUseCase forfeits the same event's
// payout between this sweep's "no row yet" check and its own Insert, the
// Insert hits the UNIQUE(event_id) constraint — caught, logged via the
// returned error being swallowed per-event (matching
// ExpirePaymentsUseCase/BulkRefundUseCase's existing best-effort,
// continue-the-batch convention), not a distributed lock.
func (uc *PayoutSweepUseCase) Execute(ctx context.Context) (int, error) {
	now := uc.clock.Now()
	eventIDs, err := uc.payouts.ListEventIDsPendingPayout(ctx, 100)
	if err != nil {
		return 0, err
	}
	paid := 0
	for _, eventID := range eventIDs {
		info, err := uc.events.GetEvent(ctx, eventID)
		if err != nil {
			continue
		}
		if now.Before(info.EndAt.Add(PayoutHoldWindow)) {
			continue
		}
		amount, err := uc.payments.SumNetAmountByEventID(ctx, eventID)
		if err != nil {
			continue
		}
		payout := &domain.Payout{
			EventID:     eventID,
			OrgID:       info.OrgID,
			AmountIDR:   amount,
			Status:      domain.PayoutStatusPaid,
			ScheduledAt: info.EndAt.Add(PayoutHoldWindow),
			PaidAt:      &now,
			CreatedAt:   now,
			UpdatedAt:   now,
		}
		if err := uc.payouts.UpsertPaid(ctx, payout); err != nil {
			continue // guard clause hit (a concurrent hold/forfeit won the race) or a transient error — either way, skip and retry next tick
		}
		_ = uc.pub.Publish(ctx, domain.PayoutFinalized{EventID: eventID, Status: string(domain.PayoutStatusPaid)})
		paid++
	}
	return paid, nil
}
