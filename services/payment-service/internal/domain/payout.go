package domain

import "time"

type PayoutID string

// PayoutStatus has no manual PROCESSING/bank-transfer-confirmation step:
// the D+7 sweep (usecase/payout_sweep.go) finalizes a row directly as
// PAID once ScheduledAt has passed — there's no real bank-transfer
// integration in this stack, same simplification precedent as
// payment-service's own gateway integration path (BR-PAY-007,
// docs/eventhub_prd/11-payment-module.md §5/§10). PENDING is the resting
// state before that: either the brief window before the sweep's first
// pass, or the state a payout returns to after Admin releases it from
// ON_HOLD (FR-ADM-003) — in both cases still eligible for the next sweep.
type PayoutStatus string

const (
	PayoutStatusPending   PayoutStatus = "PENDING"
	PayoutStatusPaid      PayoutStatus = "PAID"
	PayoutStatusForfeited PayoutStatus = "FORFEITED"
	// PayoutStatusOnHold is FR-ADM-003 — Admin places a payout ON_HOLD
	// pending dispute investigation (BR-PAY-007); the sweep skips any
	// event with an ON_HOLD row, and forfeiture (event cancellation)
	// still overrides it, since cancellation is more final than a hold.
	PayoutStatusOnHold PayoutStatus = "ON_HOLD"
)

// Payout is one row per event — the organizer's net proceeds once the D+7
// hold window elapses (FR-PAY-007), or the record of forfeiture if the
// event was cancelled before then (FR-ORG-008, FR-ADM-003). AmountIDR sums
// FeeBreakdown.NetAmount across every payment still PAID for the event at
// sweep time — MarkRefunded already transitions a refunded payment out of
// PAID, so refunds are netted out for free, no separate subtraction.
type Payout struct {
	ID          PayoutID
	EventID     string
	OrgID       string
	AmountIDR   int64
	Status      PayoutStatus
	ScheduledAt time.Time
	PaidAt      *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
