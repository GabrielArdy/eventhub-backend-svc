package usecase

import (
	"context"

	apperrors "github.com/eventhub-id/eventhub-backend/pkg/errors"
	"github.com/eventhub-id/eventhub-backend/services/event-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/event-service/internal/port"
)

type SetLayoutUseCase struct {
	events port.EventRepository
	clock  port.Clock
}

func NewSetLayoutUseCase(events port.EventRepository, clock port.Clock) *SetLayoutUseCase {
	return &SetLayoutUseCase{events: events, clock: clock}
}

type SetLayoutInput struct {
	EventID string
	OrgID   string
	Type    string // ZONE | SEAT_MAP
	Data    []byte // structured zone/seat JSON, opaque to the domain (FR-ORG-003)
}

func (uc *SetLayoutUseCase) Execute(ctx context.Context, in SetLayoutInput) error {
	event, err := uc.events.FindByID(ctx, domain.EventID(in.EventID))
	if err != nil {
		return err
	}
	if err := requireOwner(event, in.OrgID); err != nil {
		return err
	}
	canvas, err := domain.ParseCanvasData(in.Data)
	if err != nil {
		return &apperrors.ValidationError{Field: "data", Message: "invalid layout JSON"}
	}
	validTicketTypeIDs := make(map[string]bool, len(event.TicketTypes))
	for _, tt := range event.TicketTypes {
		validTicketTypeIDs[string(tt.ID)] = true
	}
	if err := canvas.ValidateAgainstTicketTypes(validTicketTypeIDs); err != nil {
		return translateDomainErr(err)
	}
	if err := event.SetLayout(domain.EventLayout{Type: domain.LayoutType(in.Type), Data: in.Data}, uc.clock.Now()); err != nil {
		return translateDomainErr(err)
	}
	return uc.events.Save(ctx, event)
}
