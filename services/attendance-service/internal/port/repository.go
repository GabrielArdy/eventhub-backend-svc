// Package port defines the interfaces the domain/usecase layer depends on
// — owned by the core, implemented by outer-ring adapters
// (07-backend-architecture.md §2.3).
package port

import (
	"context"
	"time"

	"github.com/eventhub-id/eventhub-backend/services/attendance-service/internal/domain"
)

// TicketValidityRepository owns the local TicketValidity projection.
type TicketValidityRepository interface {
	// Insert is idempotent (ON CONFLICT DO NOTHING keyed by id) — the ACL
	// consumer may see a redelivered TicketIssued event under JetStream's
	// at-least-once delivery guarantee.
	Insert(ctx context.Context, tv *domain.TicketValidity) error
	FindByID(ctx context.Context, id domain.TicketValidityID) (*domain.TicketValidity, error)
	// TryCheckIn atomically transitions VALID -> USED, guarded by a SQL
	// `WHERE status='VALID'` clause — BR-TKT-003, the single most
	// safety-critical invariant in the domain
	// (14-attendance-module.md §5, §9 acceptance criteria: two concurrent
	// scans of the same ticket must never both return VALID). Returns
	// ok=false (not an error) if the row doesn't exist or isn't VALID;
	// current carries whatever the row's state actually is so the caller
	// can report ALREADY_USED/EXPIRED/REFUNDED precisely.
	TryCheckIn(ctx context.Context, id domain.TicketValidityID, staffID string, now time.Time) (ok bool, current *domain.TicketValidity, err error)
}
