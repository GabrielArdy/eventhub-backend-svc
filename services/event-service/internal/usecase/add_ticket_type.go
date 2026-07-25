package usecase

import (
	"context"
	"time"

	apperrors "github.com/eventhub-id/eventhub-backend/pkg/errors"
	"github.com/eventhub-id/eventhub-backend/services/event-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/event-service/internal/port"
)

type AddTicketTypeUseCase struct {
	events port.EventRepository
	pub    port.EventPublisher
	clock  port.Clock
}

func NewAddTicketTypeUseCase(events port.EventRepository, pub port.EventPublisher, clock port.Clock) *AddTicketTypeUseCase {
	return &AddTicketTypeUseCase{events: events, pub: pub, clock: clock}
}

type AddTicketTypeInput struct {
	EventID     string
	OrgID       string
	Name        string
	Code        string // optional; defaults to domain.DeriveTicketTypeCode(Name) if empty
	PriceIDR    int64
	Quota       int
	SaleStartAt time.Time
	SaleEndAt   time.Time
	MaxPerUser  int
}

// Execute implements FR-ORG-004: up to 10 ticket types per event.
func (uc *AddTicketTypeUseCase) Execute(ctx context.Context, in AddTicketTypeInput) (*domain.TicketType, error) {
	event, err := uc.events.FindByID(ctx, domain.EventID(in.EventID))
	if err != nil {
		return nil, err
	}
	if err := requireOwner(event, in.OrgID); err != nil {
		return nil, err
	}
	if in.Name == "" {
		return nil, &apperrors.ValidationError{Field: "name", Message: "is required"}
	}
	price, err := domain.NewMoney(in.PriceIDR)
	if err != nil {
		return nil, &apperrors.ValidationError{Field: "price_idr", Message: "cannot be negative"}
	}
	if in.Quota <= 0 {
		return nil, &apperrors.ValidationError{Field: "quota", Message: "must be greater than zero"}
	}

	code := in.Code
	if code == "" {
		code = domain.DeriveTicketTypeCode(in.Name)
	}

	now := uc.clock.Now()
	tt := domain.TicketType{
		Name:        in.Name,
		Code:        code,
		Price:       price,
		Quota:       in.Quota,
		SaleStartAt: in.SaleStartAt,
		SaleEndAt:   in.SaleEndAt,
		MaxPerUser:  in.MaxPerUser,
		Active:      true,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := event.AddTicketType(tt, now); err != nil {
		return nil, translateDomainErr(err)
	}
	if err := uc.events.Save(ctx, event); err != nil {
		return nil, err
	}
	added := event.TicketTypes[len(event.TicketTypes)-1]
	_ = uc.pub.Publish(ctx, domain.TicketTypeCreated{
		EventID:      in.EventID,
		TicketTypeID: string(added.ID),
		Name:         added.Name,
	})
	return &added, nil
}
