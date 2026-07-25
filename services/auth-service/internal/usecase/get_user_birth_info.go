package usecase

import (
	"context"
	"time"

	"github.com/eventhub-id/eventhub-backend/services/auth-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/auth-service/internal/port"
)

// GetUserBirthInfoUseCase backs the cross-service age-verification RPC
// (01-backend-enhance.md Item 1b) — ticketing-service calls this at
// order-creation time for age-restricted events. M2M, no ownership check,
// mirrors event-service's GetPublicEvent pattern.
type GetUserBirthInfoUseCase struct {
	users port.UserRepository
}

func NewGetUserBirthInfoUseCase(users port.UserRepository) *GetUserBirthInfoUseCase {
	return &GetUserBirthInfoUseCase{users: users}
}

type GetUserBirthInfoOutput struct {
	DateOfBirth    *time.Time
	HasDateOfBirth bool
}

func (uc *GetUserBirthInfoUseCase) Execute(ctx context.Context, userID string) (*GetUserBirthInfoOutput, error) {
	user, err := uc.users.FindByID(ctx, domain.UserID(userID))
	if err != nil {
		return nil, err
	}
	return &GetUserBirthInfoOutput{
		DateOfBirth:    user.DateOfBirth,
		HasDateOfBirth: user.DateOfBirth != nil,
	}, nil
}
