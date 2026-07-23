package domain

import "time"

// DomainEvent is the Published Language contract for ticketing-service's
// outbound events (05-domain-driven-design.md §5/§6).
type DomainEvent interface {
	EventType() string
}

// OrderCreated is consumed by notification-service and (later)
// payment-service to initiate payment.
type OrderCreated struct {
	OrderID string
	UserID  string
	EventID string
	Total   int64
}

func (OrderCreated) EventType() string { return "OrderCreated" }

// OrderExpired is consumed by notification-service; also the trigger for
// releasing held inventory back to event-service.
type OrderExpired struct {
	OrderID string
	UserID  string
	EventID string
}

func (OrderExpired) EventType() string { return "OrderExpired" }

// OrderPaid is consumed by notification-service and reporting-service.
type OrderPaid struct {
	OrderID string
	UserID  string
	EventID string
}

func (OrderPaid) EventType() string { return "OrderPaid" }

// TicketIssued is consumed by attendance-service's Anti-Corruption Layer,
// which translates it into a local TicketValidity projection — the only
// way attendance-service ever learns a ticket exists
// (05-domain-driven-design.md §3.5/§7). QRTokenHash, not the raw QR token,
// crosses the service boundary: attendance-service only ever needs to
// compare a scanned token's hash against this, never the signing secret
// itself or the plaintext token at rest in a second database.
type TicketIssued struct {
	TicketID     string
	OrderID      string
	EventID      string
	TicketTypeID string
	SeatID       string // empty for ZONE tickets
	QRTokenHash  string
}

func (TicketIssued) EventType() string { return "TicketIssued" }

// SeatLockPlaced, SeatReleased, and SeatMarkedSold exist solely so the
// Gateway's WebSocket hub can push a live seat-map update (FR-SEAT-001/003,
// FR-ORG-011) — no in-process consumer of these needs to exist, unlike
// every other event in this file. One event per seat, matching
// TicketIssued's existing per-unit granularity rather than batching a
// whole order's seats into one message. Named distinctly from the
// SeatStatus constants (SeatLocked/SeatSold in seat.go) to avoid colliding
// with them in this package's identifier namespace.
type SeatLockPlaced struct {
	EventID   string
	SeatID    string
	OrderID   string
	ExpiresAt time.Time
}

func (SeatLockPlaced) EventType() string { return "SeatLocked" }

// SeatReleased fires when a held seat becomes AVAILABLE again — order
// cancellation or the expiry sweep releasing an unpaid hold.
type SeatReleased struct {
	EventID string
	SeatID  string
}

func (SeatReleased) EventType() string { return "SeatReleased" }

// SeatMarkedSold fires on payment confirmation — terminal, no further
// release is possible for this seat.
type SeatMarkedSold struct {
	EventID string
	SeatID  string
	OrderID string
}

func (SeatMarkedSold) EventType() string { return "SeatSold" }
