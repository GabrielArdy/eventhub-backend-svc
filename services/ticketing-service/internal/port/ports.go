package port

import (
	"context"
	"time"

	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal/domain"
)

// EventPublisher writes to the transactional outbox (pkg/outbox), never to
// NATS directly (05-domain-driven-design.md §5/§6).
type EventPublisher interface {
	Publish(ctx context.Context, event domain.DomainEvent) error
}

type Clock interface {
	Now() time.Time
}

// TicketTypeInfo is the subset of event-service's TicketType this service
// needs to validate and price an order — an anti-corruption snapshot, not
// a shared entity (05-domain-driven-design.md §3.2/§3.3 boundary).
type TicketTypeInfo struct {
	PriceIDR    int64
	MaxPerUser  int
	Active      bool
	SaleStartAt time.Time
	SaleEndAt   time.Time
	// Code is the ZONE sequential_code prefix (01-backend-enhance.md Item 2a).
	Code string
}

// EventInfo is the subset of event-service's Event this service needs.
type EventInfo struct {
	Status      string
	LayoutType  string                    // "" | ZONE | SEAT_MAP
	LayoutData  []byte                    // opaque JSON, only meaningful when LayoutType == SEAT_MAP
	TicketTypes map[string]TicketTypeInfo // keyed by ticket_type_id
	// AgeRestricted/MinimumAge implement Item 3a's order-time enforcement.
	AgeRestricted bool
	MinimumAge    int
}

// EventServiceClient crosses the Event Management / Ticketing bounded-
// context boundary via gRPC — the usecase layer depends on this port, not
// on any generated gRPC client type directly (07-backend-architecture.md §2.3).
type EventServiceClient interface {
	GetEvent(ctx context.Context, eventID string) (*EventInfo, error)
	// ReserveQuota implements the zone-based inventory guarantee from
	// 13-seat-reservation-module.md §5.3. Returns false (not an error)
	// when the reservation would exceed remaining quota.
	ReserveQuota(ctx context.Context, ticketTypeID string, qty int) (bool, error)
	ReleaseQuota(ctx context.Context, ticketTypeID string, qty int) error
}

// UserBirthInfo is the subset of auth-service's User this service needs
// for age-restricted event enforcement (01-backend-enhance.md Item 1b/3a).
type UserBirthInfo struct {
	DateOfBirth    *time.Time
	HasDateOfBirth bool
}

// AuthServiceClient crosses the Identity & Access / Ticketing bounded-
// context boundary via gRPC — M2M, no ownership check, mirrors
// EventServiceClient's cross-context pattern.
type AuthServiceClient interface {
	GetUserBirthInfo(ctx context.Context, userID string) (*UserBirthInfo, error)
}

// SeatLockCache is the Redis fast-path check from
// 13-seat-reservation-module.md §5.2 — an atomic check-and-set with TTL.
// TryLock returns (false, nil, nil) — not an error — when the seat is
// already locked by someone else, the fail-fast "someone beat you to this"
// case. release is nil unless locked is true.
type SeatLockCache interface {
	TryLock(ctx context.Context, seatID string, ttl time.Duration) (locked bool, release func(context.Context) error, err error)
}

// TicketQRSigner mints the single-use QR token per
// 12-ticketing-module.md §7: base64url(HMAC-SHA256(ticket_id + issued_at +
// secret_key)) — opaque, cannot be reverse-engineered into a valid ticket
// for a different ID, and cannot be forged without the server's secret.
type TicketQRSigner interface {
	Sign(ticketID string, issuedAt time.Time) string
}
