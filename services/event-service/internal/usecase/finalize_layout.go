package usecase

import (
	"context"

	"github.com/eventhub-id/eventhub-backend/services/event-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/event-service/internal/port"
)

// FinalizeLayoutUseCase implements 01-backend-enhance.md Item 3d — locks
// the seatmap/zone-map canvas and, for every SEAT-mode seat, publishes an
// EventLayoutFinalized event for ticketing-service to materialize.
// ZONE-mode sections stay purely visual (no events published for them).
// Re-finalizing while still DRAFT is idempotent by design: it re-publishes
// the full seat set so ticketing-service's consumer can simply upsert.
type FinalizeLayoutUseCase struct {
	events port.EventRepository
	pub    port.EventPublisher
	clock  port.Clock
}

func NewFinalizeLayoutUseCase(events port.EventRepository, pub port.EventPublisher, clock port.Clock) *FinalizeLayoutUseCase {
	return &FinalizeLayoutUseCase{events: events, pub: pub, clock: clock}
}

func (uc *FinalizeLayoutUseCase) Execute(ctx context.Context, eventID, orgID string) error {
	event, err := uc.events.FindByID(ctx, domain.EventID(eventID))
	if err != nil {
		return err
	}
	if err := requireOwner(event, orgID); err != nil {
		return err
	}
	if err := event.FinalizeLayout(uc.clock.Now()); err != nil {
		return translateDomainErr(err)
	}

	canvas, err := domain.ParseCanvasData(event.Layout.Data)
	if err != nil {
		// Data was already validated at SetLayout time — a parse failure
		// here would mean stored bytes were corrupted, not a caller error.
		return err
	}

	if err := uc.events.Save(ctx, event); err != nil {
		return err
	}

	for _, s := range canvas.ExtractSeatModeSeats() {
		if err := uc.pub.Publish(ctx, domain.EventLayoutFinalized{
			EventID:      eventID,
			SeatID:       s.Seat.ID,
			SeatCode:     s.Seat.SeatCode,
			TicketTypeID: s.TicketTypeID,
			X:            s.Seat.X,
			Y:            s.Seat.Y,
		}); err != nil {
			return err
		}
	}
	return nil
}
