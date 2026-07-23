package usecase

import (
	"context"

	"github.com/eventhub-id/eventhub-backend/services/event-service/internal/port"
)

// CloseExpiredTicketTypesUseCase is invoked periodically by a ticker in
// cmd/main.go — FR-TKT-006's proactive sale-window close-out. Purely
// informational freshness: CreateOrderUseCase's reactive check already
// blocks purchases past a ticket type's sale window correctly; this only
// keeps the `active` flag (visible via browse/organizer views) fresh
// without waiting for a purchase attempt to reveal it.
type CloseExpiredTicketTypesUseCase struct {
	events port.EventRepository
}

func NewCloseExpiredTicketTypesUseCase(events port.EventRepository) *CloseExpiredTicketTypesUseCase {
	return &CloseExpiredTicketTypesUseCase{events: events}
}

func (uc *CloseExpiredTicketTypesUseCase) Execute(ctx context.Context) (int64, error) {
	return uc.events.DeactivateExpiredTicketTypes(ctx)
}
