package usecase

import (
	"context"

	apperrors "github.com/eventhub-id/eventhub-backend/pkg/errors"
	"github.com/eventhub-id/eventhub-backend/services/event-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/event-service/internal/port"
)

// SetFeeBearerUseCase implements FR-ORG-012 — a standalone setter, not
// subject to CanEdit's 6h edit-lock window (fee-bearer configuration
// isn't a schedule/venue edit).
type SetFeeBearerUseCase struct {
	events port.EventRepository
	clock  port.Clock
}

func NewSetFeeBearerUseCase(events port.EventRepository, clock port.Clock) *SetFeeBearerUseCase {
	return &SetFeeBearerUseCase{events: events, clock: clock}
}

func (uc *SetFeeBearerUseCase) Execute(ctx context.Context, eventID, orgID, bearer string) error {
	event, err := uc.events.FindByID(ctx, domain.EventID(eventID))
	if err != nil {
		return err
	}
	if err := requireOwner(event, orgID); err != nil {
		return err
	}
	fb := domain.FeeBearer(bearer)
	if fb != domain.FeeBearerBuyer && fb != domain.FeeBearerOrganizer {
		return &apperrors.ValidationError{Field: "fee_bearer", Message: "must be BUYER or ORGANIZER"}
	}
	return uc.events.UpdateFeeBearer(ctx, event.ID, fb, uc.clock.Now())
}
