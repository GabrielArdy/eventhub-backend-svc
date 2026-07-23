package usecase

import (
	"context"

	"github.com/eventhub-id/eventhub-backend/services/event-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/event-service/internal/port"
)

type PublishEventUseCase struct {
	events port.EventRepository
	pub    port.EventPublisher
	clock  port.Clock
}

func NewPublishEventUseCase(events port.EventRepository, pub port.EventPublisher, clock port.Clock) *PublishEventUseCase {
	return &PublishEventUseCase{events: events, pub: pub, clock: clock}
}

// Execute implements FR-ORG-005/006 via PublishValidationPolicy.
func (uc *PublishEventUseCase) Execute(ctx context.Context, eventID, orgID string) error {
	event, err := uc.events.FindByID(ctx, domain.EventID(eventID))
	if err != nil {
		return err
	}
	if err := requireOwner(event, orgID); err != nil {
		return err
	}
	if err := event.Publish(uc.clock.Now()); err != nil {
		return translateDomainErr(err)
	}
	if err := uc.events.Save(ctx, event); err != nil {
		return err
	}
	return uc.pub.Publish(ctx, domain.EventPublished{EventID: eventID, OrgID: orgID})
}
