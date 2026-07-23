// Package outbox adapts pkg/outbox.Publisher to attendance-service's
// port.EventPublisher, translating domain.DomainEvent values into the
// generic outbox.Event shape.
package outbox

import (
	"context"

	pkgoutbox "github.com/eventhub-id/eventhub-backend/pkg/outbox"
	"github.com/eventhub-id/eventhub-backend/services/attendance-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/attendance-service/internal/port"
)

type Publisher struct {
	inner *pkgoutbox.Publisher
}

var _ port.EventPublisher = (*Publisher)(nil)

func NewPublisher(inner *pkgoutbox.Publisher) *Publisher {
	return &Publisher{inner: inner}
}

func (p *Publisher) Publish(ctx context.Context, event domain.DomainEvent) error {
	return p.inner.Publish(ctx, pkgoutbox.Event{
		EventType: event.EventType(),
		Payload:   event,
	})
}
