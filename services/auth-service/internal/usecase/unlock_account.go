package usecase

import (
	"context"

	"github.com/eventhub-id/eventhub-backend/services/auth-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/auth-service/internal/port"
)

type UnlockAccountUseCase struct {
	users port.UserRepository
	clock port.Clock
}

func NewUnlockAccountUseCase(users port.UserRepository, clock port.Clock) *UnlockAccountUseCase {
	return &UnlockAccountUseCase{users: users, clock: clock}
}

// Execute implements FR-ADM-002. Reachable only via admin-service's
// Conformist call to this RPC — no independent unlock path exists.
func (uc *UnlockAccountUseCase) Execute(ctx context.Context, userID string) error {
	user, err := uc.users.FindByID(ctx, domain.UserID(userID))
	if err != nil {
		return err
	}
	user.Unlock(uc.clock.Now())
	return uc.users.Save(ctx, user)
}
