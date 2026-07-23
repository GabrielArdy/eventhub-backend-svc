package domain

// DomainEvent is the Published Language contract for attendance-service's
// outbound events (05-domain-driven-design.md §5/§6).
type DomainEvent interface {
	EventType() string
}

// CheckInRecorded is consumed by reporting-service only — ticketing-service
// does not need this to maintain its own state
// (05-domain-driven-design.md §5). EventID is included beyond the doc's
// "(key fields)" listing since reporting-service needs it to attribute
// the check-in to an event's stats.
type CheckInRecorded struct {
	TicketID    string
	EventID     string
	CheckedInAt string // RFC3339 — kept a plain string so the event payload stays JSON-simple
	StaffID     string
}

func (CheckInRecorded) EventType() string { return "CheckInRecorded" }
