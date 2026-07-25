package domain

import "time"

type TicketID string

type TicketStatus string

const (
	TicketActive   TicketStatus = "ACTIVE"
	TicketUsed     TicketStatus = "USED"
	TicketExpired  TicketStatus = "EXPIRED"
	TicketRefunded TicketStatus = "REFUNDED"
)

// Ticket is a Ticketing & Reservation aggregate root, created only via
// ConfirmOrderPaidUseCase — immediately after payment settlement, never
// before (05-domain-driven-design.md §3.3). It therefore starts directly
// at ACTIVE; there is no persisted PENDING_PAYMENT Ticket row, since no
// Ticket exists at all until payment succeeds. QRToken is unique and
// immutable once issued (BR-TKT-003).
type Ticket struct {
	ID           TicketID
	OrderID      string
	UserID       string
	TicketTypeID TicketTypeID
	SeatID       *string
	Status       TicketStatus
	QRToken      string
	CheckinAt    *time.Time
	CheckinBy    *string
	// SeatCode/SequentialCode are the human-readable seat/section code
	// (01-backend-enhance.md Item 2a) — snapshotted onto the ticket at
	// issuance, never a live join against seats/event-service. SeatCode is
	// set for SEAT_MAP tickets (copied from the locked Seat), SequentialCode
	// for ZONE tickets ({ticket_type.code}-{sequence:05d}).
	SeatCode       *string
	SequentialCode *string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func NewTicket(id TicketID, orderID, userID string, ticketTypeID TicketTypeID, seatID *string, qrToken string, now time.Time) *Ticket {
	return &Ticket{
		ID:           id,
		OrderID:      orderID,
		UserID:       userID,
		TicketTypeID: ticketTypeID,
		SeatID:       seatID,
		Status:       TicketActive,
		QRToken:      qrToken,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
}

// MarkUsed transitions ACTIVE -> USED — the single most safety-critical
// invariant in the domain (BR-TKT-003): a Ticket can be used exactly once.
// Validation-time scanning itself (Attendance module,
// 14-attendance-module.md) is out of this pass's scope; this method exists
// so the invariant is enforceable the moment that module lands, rather
// than needing to be retrofitted here.
func (t *Ticket) MarkUsed(staffID string, now time.Time) error {
	if t.Status != TicketActive {
		return ErrTicketAlreadyUsed
	}
	t.Status = TicketUsed
	checkinAt := now
	t.CheckinAt = &checkinAt
	t.CheckinBy = &staffID
	t.UpdatedAt = now
	return nil
}
