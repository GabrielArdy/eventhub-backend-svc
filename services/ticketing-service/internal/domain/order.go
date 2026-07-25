package domain

import "time"

type OrderID string
type TicketTypeID string // opaque foreign ID from event-service, never dereferenced in-process

type OrderStatus string

const (
	StatusPendingPayment OrderStatus = "PENDING_PAYMENT"
	StatusPaid           OrderStatus = "PAID"
	StatusExpired        OrderStatus = "EXPIRED"
	StatusCancelled      OrderStatus = "CANCELLED"
	StatusRefunded       OrderStatus = "REFUNDED"
)

// OrderExpiryWindow is the seat/slot hold duration (BR-TKT-001).
const OrderExpiryWindow = 10 * time.Minute

// OrderItem references TicketTypeID as an opaque ID from the Event
// Management context — never dereferenced in-process
// (05-domain-driven-design.md §3.3). For a SEAT_MAP event, one OrderItem
// is created per seat (Quantity always 1, SeatID set); for a ZONE event,
// one aggregated OrderItem per ticket type (SeatID nil, Quantity may be
// >1) — this lets the expiry sweep know exactly which seat locks to
// release without re-deriving them from anywhere else.
type OrderItem struct {
	TicketTypeID TicketTypeID
	// TicketTypeCode is a snapshot of event-service's TicketType.Code at
	// order-creation time (01-backend-enhance.md Item 2a) — ConfirmOrderPaidUseCase
	// reads it from here rather than re-calling event-service, since the
	// ticket's sequential_code must never live-join across services.
	TicketTypeCode string
	SeatID         *string
	Quantity       int
	UnitPrice      Money
	Subtotal       Money
}

// OrderPricing mirrors the domain model's invariant: total = subtotal +
// platformFee + gatewayFee, server-computed only, never client-trusted
// (05-domain-driven-design.md §3.3). FeeCalculator (Payments context)
// isn't built yet, so PlatformFee/GatewayFee are always zero this pass.
type OrderPricing struct {
	Subtotal    Money
	PlatformFee Money
	GatewayFee  Money
	Total       Money
}

// Order is the Ticketing & Reservation aggregate root.
type Order struct {
	ID        OrderID
	UserID    string
	EventID   string
	Status    OrderStatus
	ExpiresAt time.Time
	Items     []OrderItem
	Pricing   OrderPricing
	CreatedAt time.Time
	UpdatedAt time.Time
}

// NewOrder constructs a PENDING_PAYMENT order with the 10-minute hold
// window (BR-TKT-001). Callers must have already reserved inventory for
// every item before calling this constructor — NewOrder itself performs no
// inventory side effects.
func NewOrder(userID, eventID string, items []OrderItem, now time.Time) (*Order, error) {
	if len(items) == 0 {
		return nil, ErrEmptyOrder
	}
	subtotal := Money{}
	for _, item := range items {
		if item.Quantity <= 0 {
			return nil, ErrInvalidQuantity
		}
		subtotal = subtotal.Add(item.Subtotal)
	}
	return &Order{
		UserID:    userID,
		EventID:   eventID,
		Status:    StatusPendingPayment,
		ExpiresAt: now.Add(OrderExpiryWindow),
		Items:     items,
		Pricing:   OrderPricing{Subtotal: subtotal, Total: subtotal},
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

// Expire transitions PENDING_PAYMENT -> EXPIRED. The caller is responsible
// for releasing the corresponding inventory reservation via event-service
// in the same operation — that side effect lives outside the domain layer.
func (o *Order) Expire(now time.Time) error {
	if o.Status != StatusPendingPayment {
		return ErrOrderNotPending
	}
	o.Status = StatusExpired
	o.UpdatedAt = now
	return nil
}

// MarkPaid transitions PENDING_PAYMENT -> PAID, called by
// ConfirmOrderPaidUseCase on payment-service's webhook settlement
// (FR-PAY-004). The caller is responsible for marking any SEAT_MAP seats
// SOLD in the same operation.
func (o *Order) MarkPaid(now time.Time) error {
	if o.Status != StatusPendingPayment {
		return ErrOrderNotPending
	}
	o.Status = StatusPaid
	o.UpdatedAt = now
	return nil
}

// MarkRefunded transitions PAID -> REFUNDED (FR-PAY-005/006), called by
// RefundOrderUseCase. Ticket-level USED/event-ONGOING checks happen in the
// use case, before this is called — this method only enforces the order's
// own state invariant.
func (o *Order) MarkRefunded(now time.Time) error {
	if o.Status != StatusPaid {
		return ErrOrderNotPaid
	}
	o.Status = StatusRefunded
	o.UpdatedAt = now
	return nil
}
