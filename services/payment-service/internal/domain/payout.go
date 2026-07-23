package domain

import "time"

type PayoutID string

// PayoutStatus has no manual release/execute step: the D+7 sweep
// (usecase/payout_sweep.go) creates a row directly as PAID once
// ScheduledAt has passed — there's no real bank-transfer integration in
// this stack, same simplification precedent as payment-service's own
// gateway integration path. PENDING never appears as a row's terminal
// state; it exists only as the brief window between "sweep found this
// event eligible" and "insert committed," which the forfeit path's unique
// constraint on event_id race-guards against (see PayoutRepository).
type PayoutStatus string

const (
	PayoutStatusPending   PayoutStatus = "PENDING"
	PayoutStatusPaid      PayoutStatus = "PAID"
	PayoutStatusForfeited PayoutStatus = "FORFEITED"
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
