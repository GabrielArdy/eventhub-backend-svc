package usecase

import (
	"context"

	apperrors "github.com/eventhub-id/eventhub-backend/pkg/errors"
	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal/port"
)

// GetSeatMapUseCase serves the real-time seat-availability read
// (FR-SEAT-001's REST/poll surface — the WebSocket push variant is out of
// this pass's scope).
type GetSeatMapUseCase struct {
	events port.EventServiceClient
	seats  port.SeatRepository
}

func NewGetSeatMapUseCase(events port.EventServiceClient, seats port.SeatRepository) *GetSeatMapUseCase {
	return &GetSeatMapUseCase{events: events, seats: seats}
}

func (uc *GetSeatMapUseCase) Execute(ctx context.Context, eventID string) ([]*domain.Seat, error) {
	eventInfo, err := uc.events.GetEvent(ctx, eventID)
	if err != nil {
		return nil, err
	}
	if eventInfo.LayoutType != "SEAT_MAP" {
		return nil, apperrors.ErrNotFound
	}
	if err := ensureSeatsMaterialized(ctx, uc.seats, eventID, eventInfo.LayoutData); err != nil {
		return nil, err
	}
	return uc.seats.FindByEventID(ctx, eventID)
}
