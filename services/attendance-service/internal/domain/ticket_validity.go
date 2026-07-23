// Package domain is pure Go — zero imports beyond the standard library
// (07-backend-architecture.md §2.1).
package domain

import "time"

// TicketValidityID mirrors ticketing-service's TicketID — held as an
// opaque foreign ID, never dereferenced against Ticketing's own model
// (05-domain-driven-design.md §3.5 Anti-Corruption Layer).
type TicketValidityID string

type ValidityStatus string

const (
	StatusValid    ValidityStatus = "VALID"
	StatusUsed     ValidityStatus = "USED"
	StatusExpired  ValidityStatus = "EXPIRED"
	StatusRefunded ValidityStatus = "REFUNDED"
)

// TicketValidity is a local, eventually-consistent projection — NOT the
// source of truth for ticket existence (that's ticketing-service's Ticket
// aggregate). Populated exclusively from the TicketIssued event via the
// Anti-Corruption Layer; the ACL deliberately does not adopt Ticketing's
// full Ticket shape, only the minimal fields needed to answer "is this
// valid?" (05-domain-driven-design.md §3.5/§7).
//
// The VALID -> USED transition is enforced by a guarded SQL UPDATE
// (`WHERE status='VALID'`) in the postgres adapter, not a domain method —
// there is no multi-step invariant beyond that single guard, matching the
// same pattern used for Seat and TicketType elsewhere in this codebase.
type TicketValidity struct {
	ID           TicketValidityID
	EventID      string
	TicketTypeID string
	SeatID       *string
	QRTokenHash  string
	Status       ValidityStatus
	CheckedInAt  *time.Time
	CheckedInBy  *string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func NewTicketValidity(id TicketValidityID, eventID, ticketTypeID string, seatID *string, qrTokenHash string, now time.Time) *TicketValidity {
	return &TicketValidity{
		ID:           id,
		EventID:      eventID,
		TicketTypeID: ticketTypeID,
		SeatID:       seatID,
		QRTokenHash:  qrTokenHash,
		Status:       StatusValid,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
}
