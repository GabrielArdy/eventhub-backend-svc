package usecase

import (
	"context"
	"time"

	apperrors "github.com/eventhub-id/eventhub-backend/pkg/errors"
	"github.com/eventhub-id/eventhub-backend/services/event-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/event-service/internal/port"
)

type UpdateEventUseCase struct {
	events port.EventRepository
	clock  port.Clock
}

func NewUpdateEventUseCase(events port.EventRepository, clock port.Clock) *UpdateEventUseCase {
	return &UpdateEventUseCase{events: events, clock: clock}
}

type UpdateEventInput struct {
	EventID        string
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

// Execute implements FR-ORG-007's hard edit-lock: schedule/venue mutations
// are rejected outright within 6 hours of StartAt (EditLockWindowPolicy,
// BR-ORG-001).
func (uc *UpdateEventUseCase) Execute(ctx context.Context, in UpdateEventInput) (*domain.Event, error) {
	event, err := uc.events.FindByID(ctx, domain.EventID(in.EventID))
	if err != nil {
		return nil, err
	}
	if err := requireOwner(event, in.OrgID); err != nil {
		return nil, err
	}
	now := uc.clock.Now()
	if err := event.CanEdit(now); err != nil {
		return nil, translateDomainErr(err)
	}
	if in.Title == "" {
		return nil, &apperrors.ValidationError{Field: "title", Message: "is required"}
	}
	schedule, err := domain.NewDateRange(in.StartAt, in.EndAt, now)
	if err != nil {
		return nil, &apperrors.ValidationError{Field: "schedule", Message: "end_at must be after start_at and start_at must be in the future"}
	}
	venue, err := domain.NewVenue(domain.VenueType(in.VenueType), in.VenueAddress, in.VenueOnlineURL)
	if err != nil {
		return nil, &apperrors.ValidationError{Field: "venue", Message: "address is required for OFFLINE, online_url is required for ONLINE"}
	}
	event.UpdateDetails(in.Title, domain.SanitizeDescription(in.Description), in.Category, schedule, venue, in.MaxCapacity, now)
	event.SetAgeRestriction(in.AgeRestricted, in.MinimumAge, now)
	event.SetPosterImages(in.PosterImageURL, in.PosterThumbURL, now)
	event.SetVenueCoordinates(in.VenueLatitude, in.VenueLongitude, now)
	if err := uc.events.Save(ctx, event); err != nil {
		return nil, err
	}
	return event, nil
}
