// Package port defines the interfaces the domain/usecase layer depends on
// — owned by the core, implemented by outer-ring adapters
// (07-backend-architecture.md §2.3).
package port

import (
	"context"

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
}
