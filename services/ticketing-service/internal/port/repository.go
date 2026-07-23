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
	Save(ctx context.Context, o *domain.Order) error
	FindByID(ctx context.Context, id domain.OrderID) (*domain.Order, error)
	// FindExpirable returns every PENDING_PAYMENT order whose ExpiresAt
	// has passed, for the background expiry sweep.
	FindExpirable(ctx context.Context, now time.Time, limit int) ([]*domain.Order, error)
	// SumActiveQuantity returns the caller's total quantity across
	// PENDING_PAYMENT/PAID orders for a given ticket type — the FR-TKT-003
	// per-user quota check.
	SumActiveQuantity(ctx context.Context, userID string, ticketTypeID domain.TicketTypeID) (int, error)
}
