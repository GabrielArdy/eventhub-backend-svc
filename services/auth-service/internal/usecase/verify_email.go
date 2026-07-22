package usecase

import (
	"context"

	apperrors "github.com/eventhub-id/eventhub-backend/pkg/errors"
	"github.com/eventhub-id/eventhub-backend/services/auth-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/auth-service/internal/port"
)

type VerifyEmailUseCase struct {
	users    port.UserRepository
	verifier port.VerificationTokenStore
	clock    port.Clock
}

func NewVerifyEmailUseCase(users port.UserRepository, verifier port.VerificationTokenStore, clock port.Clock) *VerifyEmailUseCase {
	return &VerifyEmailUseCase{users: users, verifier: verifier, clock: clock}
}

// Execute implements FR-AUTH-002. Re-verifying an already-verified account
// is treated as a benign no-op, not an error — a user re-clicking a stale
// link shouldn't see a failure.
func (uc *VerifyEmailUseCase) Execute(ctx context.Context, token string) error {
	userID, err := uc.verifier.ConsumeEmailVerification(ctx, token)
	if err != nil {
		return apperrors.ErrInvalidToken
	}
	user, err := uc.users.FindByID(ctx, userID)
	if err != nil {
		return err
	}
	if err := user.VerifyEmail(uc.clock.Now()); err != nil {
		if apperrors.Is(err, domain.ErrAlreadyVerified) {
			return nil
		}
		return err
	}
	return uc.users.Save(ctx, user)
}
