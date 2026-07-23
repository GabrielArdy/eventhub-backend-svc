// Package domain is pure Go — zero imports beyond the standard library
// (07-backend-architecture.md §2.1). reporting-service has no behavior
// beyond aggregation, so this package is intentionally thin — every
// counter increment is an atomic SQL UPDATE in the postgres adapter, not
// a domain method, since there is no multi-step invariant to enforce here
// (unlike Seat/TicketType/TicketValidity elsewhere in this codebase,
// which guard a state *transition*, not just a running total).
package domain

// EventStats is a local projection over an event's financial and
// attendance figures, built entirely from consumed domain events —
// EventPublished (event-service), PaymentSucceeded (payment-service),
// TicketIssued (ticketing-service), and CheckInRecorded
// (attendance-service). Never the source of truth for any of them
// (16-reporting-module.md §12 — this data's sole source of truth is each
// owning service's own model).
type EventStats struct {
	EventID      string
	OrgID        string
	TicketSold   int
	RevenueGross int64
	PlatformFee  int64
	GatewayFee   int64
	RevenueNet   int64
	CheckinCount int
	// RefundTotal (FR-RPT-001) is incremented by a RefundCompleted
	// consumer.
	RefundTotal int64
	// PayoutStatus (FR-RPT-001) mirrors payment-service's payout_status
	// enum values (PENDING|PAID|FORFEITED) as plain text — populated by a
	// PayoutFinalized consumer, never a live cross-service call.
	PayoutStatus string
}

// TicketTypeSales is the FR-RPT-002 per-ticket-type breakdown.
type TicketTypeSales struct {
	TicketTypeID string
	Count        int
}

// DailySales is the FR-RPT-002 by-day breakdown. Date is bucketed by the
// time this service processes the PaymentSucceeded event, not by any
// timestamp carried in the event payload — a simplification versus a true
// sale-time bucket, noted here since it's a real (if usually
// sub-second) approximation.
type DailySales struct {
	Date       string // YYYY-MM-DD
	Count      int
	RevenueIDR int64
}

// EventReport is the read-side aggregate GetEventReportUseCase returns —
// not itself persisted, assembled from EventStats + the two breakdowns.
type EventReport struct {
	Stats        EventStats
	ByTicketType []TicketTypeSales
	DailySales   []DailySales
}

// PlatformStats is the FR-RPT-004 admin-facing aggregate.
type PlatformStats struct {
	GMVIDR               int64
	ActiveOrganizerCount int
	EventCount           int
	// RefundRate (FR-RPT-004) = sum(refund_total_idr) / sum(revenue_gross_idr)
	// across every event, 0 when there's no GMV yet.
	RefundRate float64
}
