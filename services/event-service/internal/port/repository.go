// Package port defines the interfaces the domain/usecase layer depends on
// — owned by the core, implemented by outer-ring adapters
// (07-backend-architecture.md §2.3).
package port

import (
	"context"
	"time"

	"github.com/eventhub-id/eventhub-backend/services/event-service/internal/domain"
)

// EventRepository persists the Event aggregate atomically, including its
// child TicketTypes and Layout, in a single transaction
// (05-domain-driven-design.md §6 design note). FindByID returns the shared
// pkg/errors.ErrNotFound sentinel when no row matches.
type EventRepository interface {
	Save(ctx context.Context, e *domain.Event) error
	FindByID(ctx context.Context, id domain.EventID) (*domain.Event, error)
	// FindByOrgID returns the org's events newest-first plus the total
	// count, for pagination (08-api-requirements.md §9.2).
	FindByOrgID(ctx context.Context, orgID string, page, perPage int) ([]*domain.Event, int64, error)

	// ReserveQuota atomically increments quota_sold by qty if doing so
	// would not exceed quota, bypassing the full aggregate Save() — the
	// zone-based concurrency guarantee from
	// 13-seat-reservation-module.md §5.3. Returns false (not an error)
	// when the reservation would exceed remaining quota.
	ReserveQuota(ctx context.Context, ticketTypeID domain.TicketTypeID, qty int) (bool, error)
	// ReleaseQuota reverses a reservation — called on order expiry/cancellation.
	ReleaseQuota(ctx context.Context, ticketTypeID domain.TicketTypeID, qty int) error

	// UpdateFeeBearer implements FR-ORG-012's standalone setter.
	UpdateFeeBearer(ctx context.Context, id domain.EventID, bearer domain.FeeBearer, now time.Time) error
	// FindPublished implements FR-TKT-001's public browse — the one read
	// path in this service intentionally not org-scoped. from/to are nil
	// when unfiltered.
	FindPublished(ctx context.Context, category string, from, to *time.Time, page, perPage int) ([]*domain.Event, int64, error)
	// DeactivateExpiredTicketTypes implements FR-TKT-006's proactive
	// sale-window close-out sweep — returns the count deactivated.
	DeactivateExpiredTicketTypes(ctx context.Context) (int64, error)
}
