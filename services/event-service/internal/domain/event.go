package domain

import (
	"strings"
	"time"
	"unicode"
)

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
	Code        string // human-readable prefix used in ticketing-service's ZONE sequential_code (01-backend-enhance.md Item 2a)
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

// DeriveTicketTypeCode produces a deterministic fallback code from a ticket
// type's name when the organizer doesn't supply one explicitly — the first
// up-to-3 letters, uppercased (e.g. "Festival Pass" -> "FES"). Simple
// on purpose: not a full slugify library, just enough to seed a readable
// per-type prefix for ticketing-service's sequential ZONE codes.
func DeriveTicketTypeCode(name string) string {
	var b strings.Builder
	for _, r := range name {
		if unicode.IsLetter(r) {
			b.WriteRune(unicode.ToUpper(r))
		}
		if b.Len() >= 3 {
			break
		}
	}
	if b.Len() == 0 {
		return "TIX"
	}
	return b.String()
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

// LayoutStatus tracks the seatmap canvas's draft/finalize lifecycle
// (01-backend-enhance.md Item 3d). DRAFT is freely editable via SetLayout;
// FINALIZED is required before the event can be published, and is what
// triggers ticketing-service's seat materialization.
type LayoutStatus string

const (
	LayoutStatusDraft     LayoutStatus = "DRAFT"
	LayoutStatusFinalized LayoutStatus = "FINALIZED"
)

// EventLayout holds structured zone/seat data as opaque JSON — the domain
// only cares about its Type, never the shape of Data
// (05-domain-driven-design.md §3.2).
type EventLayout struct {
	Type   LayoutType
	Data   []byte
	Status LayoutStatus
}

// Event is the Event Management aggregate root. TicketType and EventLayout
// are its child entities — publish-time validation requires atomic
// consistency across all of them, which is why they cannot be
// independently persisted without risking an invalid published state
// (05-domain-driven-design.md §6 design note).
type Event struct {
	ID             EventID
	OrgID          string
	Title          string
	Description    string
	Category       string
	Schedule       DateRange
	Venue          Venue
	MaxCapacity    int
	Status         EventStatus
	CancelReason   string
	TicketTypes    []TicketType
	Layout         *EventLayout
	FeeBearer      FeeBearer
	AgeRestricted  bool
	MinimumAge     *int
	PosterImageURL *string
	PosterThumbURL *string
	VenueLatitude  *float64
	VenueLongitude *float64
	CreatedAt      time.Time
	UpdatedAt      time.Time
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
// A new/edited layout always starts (or reverts to) DRAFT status: any data
// change invalidates a prior finalization, so the organizer must
// re-finalize before publishing (01-backend-enhance.md Item 3d).
func (e *Event) SetLayout(layout EventLayout, now time.Time) error {
	if e.Status != StatusDraft {
		return ErrEventNotDraft
	}
	layout.Status = LayoutStatusDraft
	e.Layout = &layout
	e.UpdatedAt = now
	return nil
}

// FinalizeLayout locks the current layout data and flips it to FINALIZED
// (01-backend-enhance.md Item 3d) — a prerequisite for Publish. Re-running
// while still DRAFT-event is idempotent by design: finalizing twice before
// publish simply re-confirms the same data, letting the caller re-publish
// EventLayoutFinalized for ticketing-service to upsert against.
func (e *Event) FinalizeLayout(now time.Time) error {
	if e.Layout == nil {
		return ErrLayoutNotSet
	}
	if len(e.TicketTypes) == 0 {
		return ErrEventIncomplete
	}
	e.Layout.Status = LayoutStatusFinalized
	e.UpdatedAt = now
	return nil
}

// SetAgeRestriction implements Item 3a — organizer-set per event, enforced
// at publish time (not here) via PublishValidationPolicy so a partially
// filled-in draft doesn't block intermediate saves.
func (e *Event) SetAgeRestriction(ageRestricted bool, minimumAge *int, now time.Time) {
	e.AgeRestricted = ageRestricted
	e.MinimumAge = minimumAge
	e.UpdatedAt = now
}

// SetPosterImages implements Item 3b — event-service only ever receives
// plain URL strings already uploaded via media-service; no upload logic
// lives here.
func (e *Event) SetPosterImages(posterImageURL, posterThumbURL *string, now time.Time) {
	e.PosterImageURL = posterImageURL
	e.PosterThumbURL = posterThumbURL
	e.UpdatedAt = now
}

// SetVenueCoordinates implements Item 3c — required for OFFLINE venues at
// publish time (PublishValidationPolicy), optional before that.
func (e *Event) SetVenueCoordinates(lat, lng *float64, now time.Time) {
	e.VenueLatitude = lat
	e.VenueLongitude = lng
	e.UpdatedAt = now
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

// UpdateTicketType mutates an existing child TicketType in place. An empty
// code leaves the existing code unchanged — organizers aren't required to
// resupply it on every edit.
func (e *Event) UpdateTicketType(id TicketTypeID, name, code string, price Money, quota int, saleStartAt, saleEndAt time.Time, maxPerUser int, active bool, now time.Time) error {
	for i := range e.TicketTypes {
		if e.TicketTypes[i].ID == id {
			e.TicketTypes[i].Name = name
			if code != "" {
				e.TicketTypes[i].Code = code
			}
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
