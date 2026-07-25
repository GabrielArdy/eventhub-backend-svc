package usecase

import (
	"context"

	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal/port"
)

// HandleEventLayoutFinalizedInput is the ACL-consumer DTO for
// event-service's EventLayoutFinalized event (01-backend-enhance.md
// Item 3d) — one message per SEAT-mode seat; ZONE-mode sections never
// produce this event at all.
type HandleEventLayoutFinalizedInput struct {
	EventID      string
	SeatID       string
	SeatCode     string
	TicketTypeID string
	X            float64
	Y            float64
}

// HandleEventLayoutFinalizedUseCase materializes/updates a single Seat row
// from event-service's finalized canvas — idempotent upsert, matching this
// codebase's established upsert-as-race-backstop convention (safe against
// redelivery and re-finalization).
type HandleEventLayoutFinalizedUseCase struct {
	seats port.SeatRepository
}

func NewHandleEventLayoutFinalizedUseCase(seats port.SeatRepository) *HandleEventLayoutFinalizedUseCase {
	return &HandleEventLayoutFinalizedUseCase{seats: seats}
}

func (uc *HandleEventLayoutFinalizedUseCase) Execute(ctx context.Context, in HandleEventLayoutFinalizedInput) error {
	return uc.seats.UpsertFromLayout(ctx, domain.SeatID(in.SeatID), in.EventID, in.SeatCode, in.TicketTypeID, in.X, in.Y)
}
