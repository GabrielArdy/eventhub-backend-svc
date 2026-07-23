// Package usecase holds one small handler per consumed domain event, plus
// the two read-side report queries. Every handler here is the Anti-
// Corruption Layer for its source bounded context — none of them adopt
// the publisher's full aggregate shape, only the minimal fields needed
// for a running total (05-domain-driven-design.md §3.5/§7's pattern,
// applied uniformly across every consumed event, not just TicketIssued).
package usecase

import (
	"context"

	"github.com/eventhub-id/eventhub-backend/services/reporting-service/internal/port"
)

// EventHandlers bundles the per-event-type handlers so wire.go can pass a
// single value to each NATS consumer setup call.
type EventHandlers struct {
	stats port.StatsRepository
	clock port.Clock
}

func NewEventHandlers(stats port.StatsRepository, clock port.Clock) *EventHandlers {
	return &EventHandlers{stats: stats, clock: clock}
}

// EventPublishedPayload mirrors event-service's EventPublished event.
type EventPublishedPayload struct {
	EventID string
	OrgID   string
}

func (h *EventHandlers) HandleEventPublished(ctx context.Context, p EventPublishedPayload) error {
	return h.stats.EnsureEvent(ctx, p.EventID, p.OrgID)
}

// PaymentSucceededPayload mirrors payment-service's PaymentSucceeded event.
type PaymentSucceededPayload struct {
	PaymentID   string
	OrderID     string
	EventID     string
	UserID      string
	GrossAmount int64
	PlatformFee int64
	GatewayFee  int64
	Total       int64
}

func (h *EventHandlers) HandlePaymentSucceeded(ctx context.Context, p PaymentSucceededPayload) error {
	day := h.clock.Now().Format("2006-01-02")
	return h.stats.RecordPayment(ctx, p.EventID, p.GrossAmount, p.PlatformFee, p.GatewayFee, p.Total, day)
}

// TicketIssuedPayload mirrors ticketing-service's TicketIssued event.
type TicketIssuedPayload struct {
	TicketID     string
	OrderID      string
	EventID      string
	TicketTypeID string
	SeatID       string
	QRTokenHash  string
}

func (h *EventHandlers) HandleTicketIssued(ctx context.Context, p TicketIssuedPayload) error {
	return h.stats.RecordTicketIssued(ctx, p.EventID, p.TicketTypeID)
}

// CheckInRecordedPayload mirrors attendance-service's CheckInRecorded event.
type CheckInRecordedPayload struct {
	TicketID    string
	EventID     string
	CheckedInAt string
	StaffID     string
}

func (h *EventHandlers) HandleCheckInRecorded(ctx context.Context, p CheckInRecordedPayload) error {
	return h.stats.RecordCheckIn(ctx, p.EventID)
}

// RefundCompletedPayload mirrors payment-service's RefundCompleted event.
type RefundCompletedPayload struct {
	PaymentID string
	OrderID   string
	EventID   string
	UserID    string
	AmountIDR int64
	Reason    string
}

func (h *EventHandlers) HandleRefundCompleted(ctx context.Context, p RefundCompletedPayload) error {
	return h.stats.RecordRefund(ctx, p.EventID, p.AmountIDR)
}

// PayoutFinalizedPayload mirrors payment-service's PayoutFinalized event.
type PayoutFinalizedPayload struct {
	EventID string
	Status  string
}

func (h *EventHandlers) HandlePayoutFinalized(ctx context.Context, p PayoutFinalizedPayload) error {
	return h.stats.SetPayoutStatus(ctx, p.EventID, p.Status)
}
