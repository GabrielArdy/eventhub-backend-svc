package usecase

import (
	"context"
	"time"

	apperrors "github.com/eventhub-id/eventhub-backend/pkg/errors"
	"github.com/eventhub-id/eventhub-backend/services/event-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/event-service/internal/port"
)

type UpdateTicketTypeUseCase struct {
	events port.EventRepository
	clock  port.Clock
}

func NewUpdateTicketTypeUseCase(events port.EventRepository, clock port.Clock) *UpdateTicketTypeUseCase {
	return &UpdateTicketTypeUseCase{events: events, clock: clock}
}

type UpdateTicketTypeInput struct {
	EventID      string
	TicketTypeID string
	OrgID        string
	Name         string
	Code         string
	PriceIDR     int64
	Quota        int
	SaleStartAt  time.Time
	SaleEndAt    time.Time
	MaxPerUser   int
	Active       bool
}

func (uc *UpdateTicketTypeUseCase) Execute(ctx context.Context, in UpdateTicketTypeInput) error {
	event, err := uc.events.FindByID(ctx, domain.EventID(in.EventID))
	if err != nil {
		return err
	}
	if err := requireOwner(event, in.OrgID); err != nil {
		return err
	}
	price, err := domain.NewMoney(in.PriceIDR)
	if err != nil {
		return &apperrors.ValidationError{Field: "price_idr", Message: "cannot be negative"}
	}
	now := uc.clock.Now()
	if err := event.UpdateTicketType(domain.TicketTypeID(in.TicketTypeID), in.Name, in.Code, price, in.Quota, in.SaleStartAt, in.SaleEndAt, in.MaxPerUser, in.Active, now); err != nil {
		return translateDomainErr(err)
	}
	return uc.events.Save(ctx, event)
}
