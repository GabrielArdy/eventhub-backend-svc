// Package port defines the interfaces the usecase layer depends on —
// owned by the core, implemented by outer-ring adapters
// (07-backend-architecture.md §2.3).
package port

import (
	"context"

	"github.com/eventhub-id/eventhub-backend/services/reporting-service/internal/domain"
)

// StatsRepository owns every local projection this service maintains.
// Every Record* method is idempotent-safe against at-least-once event
// delivery in the sense that redelivery double-counts are an accepted,
// documented limitation of this pass (no event-id dedup table) — flagged
// as a gap, not silently ignored.
type StatsRepository interface {
	// EnsureEvent is called on EventPublished — idempotent upsert
	// (ON CONFLICT DO NOTHING) since it only establishes the row exists.
	EnsureEvent(ctx context.Context, eventID, orgID string) error
	// RecordPayment is called on PaymentSucceeded — increments the
	// revenue counters and the day's DailySales bucket.
	RecordPayment(ctx context.Context, eventID string, gross, platformFee, gatewayFee, net int64, day string) error
	// RecordTicketIssued is called on TicketIssued — increments
	// ticket_sold and the ticket type's count.
	RecordTicketIssued(ctx context.Context, eventID, ticketTypeID string) error
	// RecordCheckIn is called on CheckInRecorded — increments checkin_count.
	RecordCheckIn(ctx context.Context, eventID string) error
	// RecordRefund is called on RefundCompleted (FR-RPT-001).
	RecordRefund(ctx context.Context, eventID string, amountIDR int64) error
	// SetPayoutStatus is called on PayoutFinalized (FR-RPT-001).
	SetPayoutStatus(ctx context.Context, eventID, status string) error

	// GetEventReport returns pkg/errors.ErrNotFound if the event has no
	// EventStats row yet (EventPublished not yet consumed).
	GetEventReport(ctx context.Context, eventID string) (*domain.EventReport, error)
	GetPlatformStats(ctx context.Context) (*domain.PlatformStats, error)
}
