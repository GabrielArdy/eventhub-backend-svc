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
// (FR-PAY-007, FR-ADM-003). Insert and UpsertForfeited both rely on the
// DB's UNIQUE(event_id) constraint as the actual race backstop between
// the D+7 sweep and an event-cancellation forfeit landing concurrently,
// same "constraint as backstop" precedent PaymentRepository already uses
// for BR-PAY-006's webhook idempotency.
type PayoutRepository interface {
	Insert(ctx context.Context, p *domain.Payout) error
	FindByEventID(ctx context.Context, eventID string) (*domain.Payout, error)
	ListByOrgID(ctx context.Context, orgID string, limit, offset int) ([]*domain.Payout, int64, error)
	// ListEventIDsPendingPayout returns events with at least one still-PAID
	// payment and no payout row yet — candidates for the D+7 sweep.
	ListEventIDsPendingPayout(ctx context.Context, limit int) ([]string, error)
	// UpsertForfeited marks an event's payout FORFEITED, creating the row
	// if none exists yet — a no-op if a payout already went out PAID.
	UpsertForfeited(ctx context.Context, eventID, orgID string) error
}
