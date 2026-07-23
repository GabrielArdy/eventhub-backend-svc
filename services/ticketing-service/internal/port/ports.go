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
}

// EventInfo is the subset of event-service's Event this service needs.
type EventInfo struct {
	Status      string
	TicketTypes map[string]TicketTypeInfo // keyed by ticket_type_id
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
