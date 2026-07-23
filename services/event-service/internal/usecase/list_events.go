package usecase

import (
	"context"

	"github.com/eventhub-id/eventhub-backend/services/event-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/event-service/internal/port"
)

type ListEventsUseCase struct {
	events port.EventRepository
}

func NewListEventsUseCase(events port.EventRepository) *ListEventsUseCase {
	return &ListEventsUseCase{events: events}
}

type ListEventsInput struct {
	OrgID   string
	Page    int
	PerPage int
}

type ListEventsOutput struct {
	Events  []*domain.Event
	Total   int64
	Page    int
	PerPage int
}

func (uc *ListEventsUseCase) Execute(ctx context.Context, in ListEventsInput) (*ListEventsOutput, error) {
	page, perPage := in.Page, in.PerPage
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}
	events, total, err := uc.events.FindByOrgID(ctx, in.OrgID, page, perPage)
	if err != nil {
		return nil, err
	}
	return &ListEventsOutput{Events: events, Total: total, Page: page, PerPage: perPage}, nil
}
