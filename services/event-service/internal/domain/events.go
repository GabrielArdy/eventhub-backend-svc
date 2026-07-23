package domain

// DomainEvent is the Published Language contract for event-service's
// outbound events (05-domain-driven-design.md §5/§6).
type DomainEvent interface {
	EventType() string
}

// EventPublished is consumed by reporting-service.
type EventPublished struct {
	EventID string
	OrgID   string
}

func (EventPublished) EventType() string { return "EventPublished" }

// EventCancelled triggers payment-service's automatic bulk refund and
// forfeits the organizer's payout (FR-ORG-008, BR-ORG-005) — event-service
// only emits the fact; payment-service owns the refund orchestration.
type EventCancelled struct {
	EventID string
	OrgID   string
	Reason  string
}

func (EventCancelled) EventType() string { return "EventCancelled" }

// TicketTypeCreated lets downstream contexts (Ticketing) learn about new
// inventory as it's defined, ahead of publish.
type TicketTypeCreated struct {
	EventID      string
	TicketTypeID string
	Name         string
}

func (TicketTypeCreated) EventType() string { return "TicketTypeCreated" }
