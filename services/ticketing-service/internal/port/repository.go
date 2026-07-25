// Package port defines the interfaces the domain/usecase layer depends on
// — owned by the core, implemented by outer-ring adapters
// (07-backend-architecture.md §2.3).
package port

import (
	"context"
	"time"

	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal/domain"
)

// OrderRepository persists the Order aggregate including its child Items
// in a single transaction. FindByID returns the shared
// pkg/errors.ErrNotFound sentinel when no row matches.
type OrderRepository interface {
	// Insert persists a brand-new Order — o.ID must already be set by the
	// caller (CreateOrderUseCase pre-generates it so SEAT_MAP orders can
	// lock seats under the order's own ID before the row exists;
	// 13-seat-reservation-module.md §5.2 locks reference orderId).
	Insert(ctx context.Context, o *domain.Order) error
	// Update persists a status transition on an existing Order (e.g. Expire).
	Update(ctx context.Context, o *domain.Order) error
	FindByID(ctx context.Context, id domain.OrderID) (*domain.Order, error)
	// FindExpirable returns every PENDING_PAYMENT order whose ExpiresAt
	// has passed, for the background expiry sweep.
	FindExpirable(ctx context.Context, now time.Time, limit int) ([]*domain.Order, error)
	// SumActiveQuantity returns the caller's total quantity across
	// PENDING_PAYMENT/PAID orders for a given ticket type — the FR-TKT-003
	// per-user quota check.
	SumActiveQuantity(ctx context.Context, userID string, ticketTypeID domain.TicketTypeID) (int, error)
}

// SeatSeed is the minimal shape needed to materialize a Seat row from
// event-service's layout JSON.
type SeatSeed struct {
	RowLabel   string
	SeatNumber string
}

// SeatRepository owns Seat rows in ticketing-service's own DB — Seat is a
// separate aggregate from Order specifically so
// `SELECT ... FOR UPDATE SKIP LOCKED` has a durable row to contend over
// (05-domain-driven-design.md §3.3).
type SeatRepository interface {
	FindByEventID(ctx context.Context, eventID string) ([]*domain.Seat, error)
	FindByIDs(ctx context.Context, ids []domain.SeatID) ([]*domain.Seat, error)
	// EnsureMaterialized upserts seat rows parsed from event-service's
	// layout JSON on first access — idempotent (ON CONFLICT DO NOTHING),
	// since the event's layout is authored once in event-service and this
	// service only needs its own durable rows to lock against.
	EnsureMaterialized(ctx context.Context, eventID string, seeds []SeatSeed) error
	// TryLockSeat is the durable half of the dual-write sequence in
	// 13-seat-reservation-module.md §5.2: SELECT ... FOR UPDATE SKIP
	// LOCKED, then a guarded UPDATE. Returns false (not an error) if the
	// seat doesn't exist or isn't AVAILABLE.
	TryLockSeat(ctx context.Context, seatID domain.SeatID, orderID string, until time.Time) (bool, error)
	ReleaseSeat(ctx context.Context, seatID domain.SeatID) error
	MarkSeatSold(ctx context.Context, seatID domain.SeatID) error
	// UpsertFromLayout idempotently materializes/updates a single seat row
	// from a SEAT-mode canvas section (01-backend-enhance.md Item 3d) — the
	// async EventLayoutFinalized consumer's write path, keyed by the
	// canvas-authored seat ID (a UUID) rather than row/number like the
	// legacy EnsureMaterialized path.
	UpsertFromLayout(ctx context.Context, id domain.SeatID, eventID, seatCode, ticketTypeID string, x, y float64) error
}

// TicketRepository persists the Ticket aggregate — created only by
// ConfirmOrderPaidUseCase (05-domain-driven-design.md §3.3).
type TicketRepository interface {
	// InsertBatch persists every Ticket created for one paid order in a
	// single call — always inserted together, never individually.
	InsertBatch(ctx context.Context, tickets []*domain.Ticket) error
	FindByID(ctx context.Context, id domain.TicketID) (*domain.Ticket, error)
	// FindByUserID returns the caller's tickets newest-first, optionally
	// filtered by status (empty string means no filter) — FR-TKT-007.
	FindByUserID(ctx context.Context, userID string, status string) ([]*domain.Ticket, error)
	// FindByOrderID returns every ticket belonging to an order — used by
	// RefundOrderUseCase to check none are already USED before refunding.
	FindByOrderID(ctx context.Context, orderID string) ([]*domain.Ticket, error)
	// MarkRefundedByOrderID transitions every ACTIVE ticket on the order to
	// REFUNDED in one statement (FR-PAY-005/006) — the caller has already
	// verified none are USED, so this is a plain bulk status update, not a
	// per-ticket domain round trip like InsertBatch's creation path.
	MarkRefundedByOrderID(ctx context.Context, orderID string, now time.Time) error
	// NextSequentialNumber atomically increments and returns the per-
	// ticket-type counter backing ZONE tickets' sequential_code
	// (01-backend-enhance.md Item 2a).
	NextSequentialNumber(ctx context.Context, ticketTypeID string) (int, error)
}
