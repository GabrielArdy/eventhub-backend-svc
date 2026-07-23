package usecase

import (
	"context"

	"github.com/eventhub-id/eventhub-backend/services/event-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/event-service/internal/port"
)

type CancelEventUseCase struct {
	events port.EventRepository
	pub    port.EventPublisher
	clock  port.Clock
}

func NewCancelEventUseCase(events port.EventRepository, pub port.EventPublisher, clock port.Clock) *CancelEventUseCase {
	return &CancelEventUseCase{events: events, pub: pub, clock: clock}
}

// Execute implements FR-ORG-008: cancels a published event and emits
// EventCancelled, which payment-service consumes to trigger the automatic
// 100% bulk refund and forfeit the organizer's payout — both out of this
// service's bounded context.
func (uc *CancelEventUseCase) Execute(ctx context.Context, eventID, orgID, reason string) error {
	event, err := uc.events.FindByID(ctx, domain.EventID(eventID))
	if err != nil {
		return err
	}
	if err := requireOwner(event, orgID); err != nil {
		return err
	}
	if err := event.Cancel(reason, uc.clock.Now()); err != nil {
		return translateDomainErr(err)
	}
	if err := uc.events.Save(ctx, event); err != nil {
		return err
	}
	return uc.pub.Publish(ctx, domain.EventCancelled{EventID: eventID, OrgID: orgID, Reason: reason})
}
