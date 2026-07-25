package usecase

import (
	"context"
	"time"

	apperrors "github.com/eventhub-id/eventhub-backend/pkg/errors"
	"github.com/eventhub-id/eventhub-backend/services/event-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/event-service/internal/port"
)

type CreateEventUseCase struct {
	events port.EventRepository
	clock  port.Clock
}

func NewCreateEventUseCase(events port.EventRepository, clock port.Clock) *CreateEventUseCase {
	return &CreateEventUseCase{events: events, clock: clock}
}

type CreateEventInput struct {
	OrgID          string
	Title          string
	Description    string
	Category       string
	StartAt        time.Time
	EndAt          time.Time
	VenueType      string
	VenueAddress   string
	VenueOnlineURL string
	MaxCapacity    int
	AgeRestricted  bool
	MinimumAge     *int
	PosterImageURL *string
	PosterThumbURL *string
	VenueLatitude  *float64
	VenueLongitude *float64
}

type CreateEventOutput struct {
	EventID string
}

// Execute implements FR-ORG-001/002: create a DRAFT event with a
// self-validating schedule and venue.
func (uc *CreateEventUseCase) Execute(ctx context.Context, in CreateEventInput) (*CreateEventOutput, error) {
	if in.Title == "" {
		return nil, &apperrors.ValidationError{Field: "title", Message: "is required"}
	}
	if in.MaxCapacity <= 0 {
		return nil, &apperrors.ValidationError{Field: "max_capacity", Message: "must be greater than zero"}
	}
	now := uc.clock.Now()
	schedule, err := domain.NewDateRange(in.StartAt, in.EndAt, now)
	if err != nil {
		return nil, &apperrors.ValidationError{Field: "schedule", Message: "end_at must be after start_at and start_at must be in the future"}
	}
	venue, err := domain.NewVenue(domain.VenueType(in.VenueType), in.VenueAddress, in.VenueOnlineURL)
	if err != nil {
		return nil, &apperrors.ValidationError{Field: "venue", Message: "address is required for OFFLINE, online_url is required for ONLINE"}
	}

	event := domain.NewEvent(in.OrgID, in.Title, domain.SanitizeDescription(in.Description), in.Category, schedule, venue, in.MaxCapacity, now)
	event.SetAgeRestriction(in.AgeRestricted, in.MinimumAge, now)
	event.SetPosterImages(in.PosterImageURL, in.PosterThumbURL, now)
	event.SetVenueCoordinates(in.VenueLatitude, in.VenueLongitude, now)
	if err := uc.events.Save(ctx, event); err != nil {
		return nil, err
	}
	return &CreateEventOutput{EventID: string(event.ID)}, nil
}
