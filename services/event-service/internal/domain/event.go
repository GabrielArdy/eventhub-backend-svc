package domain

import "time"

type EventID string
type TicketTypeID string

type EventStatus string

const (
	StatusDraft     EventStatus = "DRAFT"
	StatusPublished EventStatus = "PUBLISHED"
	StatusOngoing   EventStatus = "ONGOING"
	StatusCompleted EventStatus = "COMPLETED"
	StatusCancelled EventStatus = "CANCELLED"
	StatusPostponed EventStatus = "POSTPONED"
)

// MaxTicketTypesPerEvent is the ≤10-per-event constraint
// (05-domain-driven-design.md §3.2).
const MaxTicketTypesPerEvent = 10

// TicketType is a child entity of Event — never persisted or mutated
// independently of its parent aggregate (05-domain-driven-design.md §3.2).
type TicketType struct {
	ID          TicketTypeID
	Name        string
	Price       Money
	Quota       int
	QuotaSold   int
	SaleStartAt time.Time
	SaleEndAt   time.Time
	MaxPerUser  int
	Active      bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// FeeBearer (FR-ORG-012) decides who pays the platform/gateway fee on
// this event's payments. Defaults to BUYER, preserving the behavior every
// event had before this field existed.
type FeeBearer string

const (
	FeeBearerBuyer     FeeBearer = "BUYER"
	FeeBearerOrganizer FeeBearer = "ORGANIZER"
)

type LayoutType string

const (
	LayoutZone    LayoutType = "ZONE"
	LayoutSeatMap LayoutType = "SEAT_MAP"
)

// EventLayout holds structured zone/seat data as opaque JSON — the domain
// only cares about its Type, never the shape of Data
// (05-domain-driven-design.md §3.2).
type EventLayout struct {
	Type LayoutType
	Data []byte
}

// Event is the Event Management aggregate root. TicketType and EventLayout
// are its child entities — publish-time validation requires atomic
// consistency across all of them, which is why they cannot be
// independently persisted without risking an invalid published state
// (05-domain-driven-design.md §6 design note).
type Event struct {
	ID           EventID
	OrgID        string
	Title        string
	Description  string
	Category     string
	Schedule     DateRange
	Venue        Venue
	MaxCapacity  int
	Status       EventStatus
	CancelReason string
	TicketTypes  []TicketType
	Layout       *EventLayout
	FeeBearer    FeeBearer
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// NewEvent constructs a new DRAFT event (FR-ORG-001).
func NewEvent(orgID, title, description, category string, schedule DateRange, venue Venue, maxCapacity int, now time.Time) *Event {
	return &Event{
		OrgID:       orgID,
		Title:       title,
		Description: description,
		Category:    category,
		Schedule:    schedule,
		Venue:       venue,
		MaxCapacity: maxCapacity,
		Status:      StatusDraft,
		FeeBearer:   FeeBearerBuyer,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

// SetFeeBearer implements FR-ORG-012 — a standalone setter rather than
// folded into UpdateDetails, since fee-bearer configuration isn't a
// schedule/venue edit and shouldn't be blocked by CanEdit's 6h edit-lock
// window.
func (e *Event) SetFeeBearer(bearer FeeBearer, now time.Time) {
	e.FeeBearer = bearer
	e.UpdatedAt = now
}

// CanEdit enforces BR-ORG-001 via EditLockWindowPolicy.
func (e *Event) CanEdit(now time.Time) error {
	return EditLockWindowPolicy{}.Check(e.Schedule.StartAt, now)
}

// UpdateDetails mutates the editable fields. Callers must check CanEdit
// first — this method does not re-check the edit-lock window itself.
func (e *Event) UpdateDetails(title, description, category string, schedule DateRange, venue Venue, maxCapacity int, now time.Time) {
	e.Title = title
	e.Description = description
	e.Category = category
	e.Schedule = schedule
	e.Venue = venue
	e.MaxCapacity = maxCapacity
	e.UpdatedAt = now
}

// SetLayout replaces the event's layout — only valid while DRAFT (FR-ORG-003).
func (e *Event) SetLayout(layout EventLayout, now time.Time) error {
	if e.Status != StatusDraft {
		return ErrEventNotDraft
	}
	e.Layout = &layout
	e.UpdatedAt = now
	return nil
}

// AddTicketType appends a new TicketType, enforcing the ≤10-per-event
// constraint (FR-ORG-004).
func (e *Event) AddTicketType(tt TicketType, now time.Time) error {
	if len(e.TicketTypes) >= MaxTicketTypesPerEvent {
		return ErrTooManyTicketTypes
	}
	e.TicketTypes = append(e.TicketTypes, tt)
	e.UpdatedAt = now
	return nil
}

// UpdateTicketType mutates an existing child TicketType in place.
func (e *Event) UpdateTicketType(id TicketTypeID, name string, price Money, quota int, saleStartAt, saleEndAt time.Time, maxPerUser int, active bool, now time.Time) error {
	for i := range e.TicketTypes {
		if e.TicketTypes[i].ID == id {
			e.TicketTypes[i].Name = name
			e.TicketTypes[i].Price = price
			e.TicketTypes[i].Quota = quota
			e.TicketTypes[i].SaleStartAt = saleStartAt
			e.TicketTypes[i].SaleEndAt = saleEndAt
			e.TicketTypes[i].MaxPerUser = maxPerUser
			e.TicketTypes[i].Active = active
			e.TicketTypes[i].UpdatedAt = now
			e.UpdatedAt = now
			return nil
		}
	}
	return ErrTicketTypeNotFound
}

// Publish runs PublishValidationPolicy (BR-ORG-002/004) and transitions
// DRAFT -> PUBLISHED (FR-ORG-005/006).
func (e *Event) Publish(now time.Time) error {
	if e.Status != StatusDraft {
		return ErrEventNotDraft
	}
	if err := (PublishValidationPolicy{}).Check(e); err != nil {
		return err
	}
	e.Status = StatusPublished
	e.UpdatedAt = now
	return nil
}

// Cancel transitions PUBLISHED/ONGOING -> CANCELLED, terminal and
// irreversible (FR-ORG-008). The bulk-refund side effect is orchestrated by
// payment-service, consuming the EventCancelled domain event the caller
// publishes — event-service's own responsibility ends at this transition.
func (e *Event) Cancel(reason string, now time.Time) error {
	if e.Status != StatusPublished && e.Status != StatusOngoing {
		return ErrEventNotPublished
	}
	e.Status = StatusCancelled
	e.CancelReason = reason
	e.UpdatedAt = now
	return nil
}
