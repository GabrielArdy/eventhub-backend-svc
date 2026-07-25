package port

import (
	"context"
	"time"

	"github.com/eventhub-id/eventhub-backend/services/event-service/internal/domain"
)

// EventPublisher writes to the transactional outbox (pkg/outbox), never to
// NATS directly (05-domain-driven-design.md §5/§6).
type EventPublisher interface {
	Publish(ctx context.Context, event domain.DomainEvent) error
}

type Clock interface {
	Now() time.Time
}

// GeocodeResult is a single forward/reverse geocoding match — deliberately
// narrow (just what the frontend needs to let an organizer pick a venue
// point), not a full passthrough of whatever the provider returns
// (01-backend-enhance.md Item 3c).
type GeocodeResult struct {
	DisplayName string
	Latitude    float64
	Longitude   float64
}

// GeocodeClient abstracts the geocoding provider — implemented against the
// Nominatim HTTP API shape (works against a self-hosted instance or any
// Nominatim-compatible commercial provider via NOMINATIM_BASE_URL). The
// backend proxies every geocoding call so the frontend never talks to a
// geocoding provider directly (rate-limit/attribution policy compliance).
type GeocodeClient interface {
	Search(ctx context.Context, query string) ([]GeocodeResult, error)
	Reverse(ctx context.Context, lat, lng float64) (*GeocodeResult, error)
}
