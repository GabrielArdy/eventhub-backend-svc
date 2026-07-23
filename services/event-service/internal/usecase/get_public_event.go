package usecase

import (
	"context"

	"github.com/eventhub-id/eventhub-backend/services/event-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/event-service/internal/port"
)

// GetPublicEventUseCase serves the internal M2M GetPublicEvent RPC — no
// ownership check, since ticketing-service (and future public browse
// callers) legitimately need to read any event across the bounded-context
// boundary (05-domain-driven-design.md §6 Conformist pattern).
type GetPublicEventUseCase struct {
	events port.EventRepository
}

func NewGetPublicEventUseCase(events port.EventRepository) *GetPublicEventUseCase {
	return &GetPublicEventUseCase{events: events}
}

func (uc *GetPublicEventUseCase) Execute(ctx context.Context, id string) (*domain.Event, error) {
	return uc.events.FindByID(ctx, domain.EventID(id))
}
