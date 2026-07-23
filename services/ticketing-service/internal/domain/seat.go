package domain

import "time"

type SeatID string

type SeatStatus string

const (
	SeatAvailable   SeatStatus = "AVAILABLE"
	SeatLocked      SeatStatus = "LOCKED"
	SeatSold        SeatStatus = "SOLD"
	SeatUnavailable SeatStatus = "UNAVAILABLE"
)

// SeatLockDuration is the seat hold window (BR-TKT-001) — identical to
// OrderExpiryWindow, since both are governed by the same 10-minute rule
// (13-seat-reservation-module.md §7).
const SeatLockDuration = 10 * time.Minute

// Seat is a separate aggregate from Order — an Order can reference
// multiple Seats, and multiple concurrent Orders race to claim a Seat, so
// each Seat needs its own row to contend over via
// `SELECT ... FOR UPDATE SKIP LOCKED` (05-domain-driven-design.md §3.3).
// The actual AVAILABLE->LOCKED transition is enforced by a guarded SQL
// UPDATE (`WHERE status='AVAILABLE'`) in the postgres adapter, not by a
// method here — there is no multi-step invariant beyond that single guard,
// so a domain-layer state-transition method would just duplicate it.
type Seat struct {
	ID              SeatID
	EventID         string
	RowLabel        string
	SeatNumber      string
	Status          SeatStatus
	LockedByOrderID *string
	LockedUntil     *time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}
