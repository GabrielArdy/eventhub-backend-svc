// Package port defines the interfaces the domain/usecase layer depends on
// — owned by the core, implemented by outer-ring adapters
// (07-backend-architecture.md §2.3).
package port

import (
	"context"
	"time"

	"github.com/eventhub-id/eventhub-backend/services/payment-service/internal/domain"
)

// PaymentRepository persists the Payment aggregate. FindByID/FindByOrderID
// /FindByIdempotencyKey return the shared pkg/errors.ErrNotFound sentinel
// when no row matches. Insert relies on the DB's unique constraints on
// order_id and idempotency_key (10-database-design.md §7.4) as the actual
// correctness guarantee for PAYMENT_EXISTS and BR-PAY-006's dedup.
type PaymentRepository interface {
	Insert(ctx context.Context, p *domain.Payment) error
	Update(ctx context.Context, p *domain.Payment) error
	FindByID(ctx context.Context, id domain.PaymentID) (*domain.Payment, error)
	FindByOrderID(ctx context.Context, orderID string) (*domain.Payment, error)
	FindByIdempotencyKey(ctx context.Context, key string) (*domain.Payment, error)
	// FindExpirable returns every WAITING_PAYMENT payment whose ExpiresAt
	// has passed, for the background TTL sweep (BR-PAY-001).
	FindExpirable(ctx context.Context, now time.Time, limit int) ([]*domain.Payment, error)
	// FindPaidByEventID returns every PAID payment for an event — feeds
	// BulkRefundUseCase's FR-PAY-006 fan-out on EventCancelled.
	FindPaidByEventID(ctx context.Context, eventID string) ([]*domain.Payment, error)
	// SumNetAmountByEventID feeds the D+7 payout sweep (FR-PAY-007) —
	// summing only still-PAID payments nets out refunds for free, since
	// MarkRefunded already transitions a refunded payment out of PAID.
	SumNetAmountByEventID(ctx context.Context, eventID string) (int64, error)
}

// RefundRepository persists Refund audit rows — always inserted, whether
// the refund attempt succeeded or was rejected. Insert populates r.ID from
// the generated row.
type RefundRepository interface {
	Insert(ctx context.Context, r *domain.Refund) error
}

// PayoutRepository persists the Payout aggregate — one row per event
// (FR-PAY-007, FR-ADM-003). UpsertPaid/UpsertForfeited/Hold all rely on
// the DB's UNIQUE(event_id) constraint as the actual race backstop
// between the D+7 sweep, an event-cancellation forfeit, and an Admin
// hold landing concurrently, same "constraint as backstop" precedent
// PaymentRepository already uses for BR-PAY-006's webhook idempotency.
type PayoutRepository interface {
	// UpsertPaid finalizes a payout as PAID — an upsert since a PENDING
	// row may already exist (left behind by a since-released ON_HOLD).
	UpsertPaid(ctx context.Context, p *domain.Payout) error
	FindByEventID(ctx context.Context, eventID string) (*domain.Payout, error)
	ListByOrgID(ctx context.Context, orgID string, limit, offset int) ([]*domain.Payout, int64, error)
	// ListEventIDsPendingPayout returns events with at least one still-PAID
	// payment and no terminal/held payout row yet — candidates for the D+7
	// sweep.
	ListEventIDsPendingPayout(ctx context.Context, limit int) ([]string, error)
	// UpsertForfeited marks an event's payout FORFEITED, creating the row
	// if none exists yet — a no-op if a payout already went out PAID.
	// Overrides ON_HOLD: cancellation is more final than a dispute hold.
	UpsertForfeited(ctx context.Context, eventID, orgID string) error
	// Hold implements FR-ADM-003 — Admin places a payout ON_HOLD pending
	// dispute investigation (BR-PAY-007), creating a placeholder row if
	// none exists yet. A no-op against an already-PAID/FORFEITED payout —
	// those are terminal.
	Hold(ctx context.Context, eventID, orgID string, scheduledAt time.Time) error
	// Release reverts an ON_HOLD payout back to PENDING once a dispute
	// resolves, making it eligible for the next sweep pass again. A no-op
	// against anything not currently ON_HOLD.
	Release(ctx context.Context, eventID string) error
}
