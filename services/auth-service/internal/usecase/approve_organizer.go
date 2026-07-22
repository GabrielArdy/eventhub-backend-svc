package usecase

import (
	"context"

	"github.com/eventhub-id/eventhub-backend/services/auth-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/auth-service/internal/port"
)

type ApproveOrganizerApplicationUseCase struct {
	users        port.UserRepository
	applications port.OrganizerApplicationRepository
	clock        port.Clock
}

func NewApproveOrganizerApplicationUseCase(users port.UserRepository, applications port.OrganizerApplicationRepository, clock port.Clock) *ApproveOrganizerApplicationUseCase {
	return &ApproveOrganizerApplicationUseCase{users: users, applications: applications, clock: clock}
}

type ApproveOrganizerApplicationOutput struct {
	UserID string
	OrgID  string
}

// Execute is called exclusively by admin-service (FR-ADM-001, Conformist
// pattern, 05-domain-driven-design.md §6) — the only path that transitions
// a User's Role from END_USER to ORGANIZER.
func (uc *ApproveOrganizerApplicationUseCase) Execute(ctx context.Context, applicationID string) (*ApproveOrganizerApplicationOutput, error) {
	app, err := uc.applications.FindByID(ctx, domain.ApplicationID(applicationID))
	if err != nil {
		return nil, err
	}

	now := uc.clock.Now()
	if err := app.Approve(now); err != nil {
		return nil, err
	}
	if err := uc.applications.Save(ctx, app); err != nil {
		return nil, err
	}

	user, err := uc.users.FindByID(ctx, app.UserID)
	if err != nil {
		return nil, err
	}
	orgID := string(app.ID) // one organizer = one org; no multi-org membership modeled at this scope
	user.PromoteToOrganizer(orgID, now)
	if err := uc.users.Save(ctx, user); err != nil {
		return nil, err
	}

	return &ApproveOrganizerApplicationOutput{UserID: string(user.ID), OrgID: orgID}, nil
}

type RejectOrganizerApplicationUseCase struct {
	applications port.OrganizerApplicationRepository
	clock        port.Clock
}

func NewRejectOrganizerApplicationUseCase(applications port.OrganizerApplicationRepository, clock port.Clock) *RejectOrganizerApplicationUseCase {
	return &RejectOrganizerApplicationUseCase{applications: applications, clock: clock}
}

func (uc *RejectOrganizerApplicationUseCase) Execute(ctx context.Context, applicationID, reason string) error {
	app, err := uc.applications.FindByID(ctx, domain.ApplicationID(applicationID))
	if err != nil {
		return err
	}
	if err := app.Reject(reason, uc.clock.Now()); err != nil {
		return err
	}
	return uc.applications.Save(ctx, app)
}
