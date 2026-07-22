package usecase

import (
	"context"

	apperrors "github.com/eventhub-id/eventhub-backend/pkg/errors"
	"github.com/eventhub-id/eventhub-backend/services/auth-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/auth-service/internal/port"
)

type ApplyOrganizerUseCase struct {
	users        port.UserRepository
	applications port.OrganizerApplicationRepository
	events       port.EventPublisher
	clock        port.Clock
}

func NewApplyOrganizerUseCase(
	users port.UserRepository,
	applications port.OrganizerApplicationRepository,
	events port.EventPublisher,
	clock port.Clock,
) *ApplyOrganizerUseCase {
	return &ApplyOrganizerUseCase{users: users, applications: applications, events: events, clock: clock}
}

type ApplyOrganizerInput struct {
	UserID              string
	OrganizationName    string
	IdentityDocumentURL string
}

type ApplyOrganizerOutput struct {
	ApplicationID string
	Status        string
}

// Execute implements FR-AUTH-006: submitting an application requires an
// existing END_USER and enforces "at most one PENDING application per
// User" — a second attempt while one is already pending is rejected
// rather than silently creating a duplicate.
func (uc *ApplyOrganizerUseCase) Execute(ctx context.Context, in ApplyOrganizerInput) (*ApplyOrganizerOutput, error) {
	userID := domain.UserID(in.UserID)

	user, err := uc.users.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if user.Role != domain.RoleEndUser {
		return nil, &apperrors.ValidationError{Field: "role", Message: "only an END_USER may apply to become an ORGANIZER"}
	}

	if _, err := uc.applications.FindPendingByUserID(ctx, userID); err == nil {
		return nil, apperrors.ErrOrganizerAppPending
	} else if !apperrors.Is(err, apperrors.ErrNotFound) {
		return nil, err
	}

	app := domain.NewOrganizerApplication(userID, in.OrganizationName, in.IdentityDocumentURL, uc.clock.Now())
	if err := uc.applications.Save(ctx, app); err != nil {
		return nil, err
	}

	if err := uc.events.Publish(ctx, domain.OrganizerApplicationSubmitted{
		ApplicationID: string(app.ID),
		UserID:        in.UserID,
	}); err != nil {
		return nil, err
	}

	return &ApplyOrganizerOutput{ApplicationID: string(app.ID), Status: string(app.Status)}, nil
}
