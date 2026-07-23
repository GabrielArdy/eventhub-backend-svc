package usecase

import (
	"context"

	"github.com/eventhub-id/eventhub-backend/services/event-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/event-service/internal/port"
)

type GetEventUseCase struct {
	events port.EventRepository
}

func NewGetEventUseCase(events port.EventRepository) *GetEventUseCase {
	return &GetEventUseCase{events: events}
}

// Execute fetches an event by ID and enforces ownership — every RPC in
// this service's current (Organizer module) scope is owner-only
// (08-api-requirements.md §9.2).
func (uc *GetEventUseCase) Execute(ctx context.Context, id, orgID string) (*domain.Event, error) {
	event, err := uc.events.FindByID(ctx, domain.EventID(id))
	if err != nil {
		return nil, err
	}
	if err := requireOwner(event, orgID); err != nil {
		return nil, err
	}
	return event, nil
}
