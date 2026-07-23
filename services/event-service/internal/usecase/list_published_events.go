package usecase

import (
	"context"
	"time"

	"github.com/eventhub-id/eventhub-backend/services/event-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/event-service/internal/port"
)

// ListPublishedEventsUseCase implements FR-TKT-001 — the one read path in
// this service intentionally not org-scoped: a public browse/search over
// every PUBLISHED event, no ownership check.
type ListPublishedEventsUseCase struct {
	events port.EventRepository
}

func NewListPublishedEventsUseCase(events port.EventRepository) *ListPublishedEventsUseCase {
	return &ListPublishedEventsUseCase{events: events}
}

type ListPublishedEventsInput struct {
	Category string
	From     *time.Time
	To       *time.Time
	Page     int
	PerPage  int
}

type ListPublishedEventsOutput struct {
	Events  []*domain.Event
	Total   int64
	Page    int
	PerPage int
}

func (uc *ListPublishedEventsUseCase) Execute(ctx context.Context, in ListPublishedEventsInput) (*ListPublishedEventsOutput, error) {
	page, perPage := in.Page, in.PerPage
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}
	events, total, err := uc.events.FindPublished(ctx, in.Category, in.From, in.To, page, perPage)
	if err != nil {
		return nil, err
	}
	return &ListPublishedEventsOutput{Events: events, Total: total, Page: page, PerPage: perPage}, nil
}
