package usecase

import (
	"context"

	"github.com/eventhub-id/eventhub-backend/services/attendance-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/attendance-service/internal/port"
)

// TicketIssuedPayload mirrors ticketing-service's TicketIssued event shape
// — a DTO, deliberately not a shared domain.* type
// (05-domain-driven-design.md §8 acceptance criteria: "No two services
// share a Go struct definition for domain data across a process boundary").
type TicketIssuedPayload struct {
	TicketID     string
	OrderID      string
	EventID      string
	TicketTypeID string
	SeatID       string
	QRTokenHash  string
}

// HandleTicketIssuedUseCase is the Anti-Corruption Layer
// (05-domain-driven-design.md §3.5/§7): the only path by which
// attendance-service ever learns a ticket exists. It translates the event
// into the local, minimal TicketValidity projection — never adopting
// Ticketing's full Ticket/Order/pricing shape.
type HandleTicketIssuedUseCase struct {
	tickets port.TicketValidityRepository
	clock   port.Clock
}

func NewHandleTicketIssuedUseCase(tickets port.TicketValidityRepository, clock port.Clock) *HandleTicketIssuedUseCase {
	return &HandleTicketIssuedUseCase{tickets: tickets, clock: clock}
}

func (uc *HandleTicketIssuedUseCase) Execute(ctx context.Context, payload TicketIssuedPayload) error {
	var seatID *string
	if payload.SeatID != "" {
		seatID = &payload.SeatID
	}
	tv := domain.NewTicketValidity(
		domain.TicketValidityID(payload.TicketID),
		payload.EventID,
		payload.TicketTypeID,
		seatID,
		payload.QRTokenHash,
		uc.clock.Now(),
	)
	return uc.tickets.Insert(ctx, tv)
}
