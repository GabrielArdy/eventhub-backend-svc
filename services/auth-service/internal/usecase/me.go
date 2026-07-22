package usecase

import (
	"context"

	"github.com/eventhub-id/eventhub-backend/services/auth-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/auth-service/internal/port"
)

type GetMeUseCase struct {
	users port.UserRepository
}

func NewGetMeUseCase(users port.UserRepository) *GetMeUseCase {
	return &GetMeUseCase{users: users}
}

type MeOutput struct {
	UserID         string
	FullName       string
	Email          string
	Role           string
	AvatarURL      string
	EmailVerified  bool
	CreatedAt      string
}

func (uc *GetMeUseCase) Execute(ctx context.Context, userID string) (*MeOutput, error) {
	user, err := uc.users.FindByID(ctx, domain.UserID(userID))
	if err != nil {
		return nil, err
	}
	return toMeOutput(user), nil
}

type UpdateMeUseCase struct {
	users port.UserRepository
	clock port.Clock
}

func NewUpdateMeUseCase(users port.UserRepository, clock port.Clock) *UpdateMeUseCase {
	return &UpdateMeUseCase{users: users, clock: clock}
}

type UpdateMeInput struct {
	UserID    string
	FullName  string
	AvatarURL string
}

// Execute implements FR-AUTH-008 (profile update: name, avatar).
func (uc *UpdateMeUseCase) Execute(ctx context.Context, in UpdateMeInput) (*MeOutput, error) {
	user, err := uc.users.FindByID(ctx, domain.UserID(in.UserID))
	if err != nil {
		return nil, err
	}
	user.UpdateProfile(in.FullName, in.AvatarURL, uc.clock.Now())
	if err := uc.users.Save(ctx, user); err != nil {
		return nil, err
	}
	return toMeOutput(user), nil
}

func toMeOutput(user *domain.User) *MeOutput {
	return &MeOutput{
		UserID:        string(user.ID),
		FullName:      user.FullName,
		Email:         user.Email.String(),
		Role:          string(user.Role),
		AvatarURL:     user.AvatarURL,
		EmailVerified: user.Status == domain.UserActive,
		CreatedAt:     user.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}
