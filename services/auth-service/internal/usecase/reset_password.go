package usecase

import (
	"context"

	apperrors "github.com/eventhub-id/eventhub-backend/pkg/errors"
	"github.com/eventhub-id/eventhub-backend/services/auth-service/internal/port"
)

type ResetPasswordUseCase struct {
	users         port.UserRepository
	verifier      port.VerificationTokenStore
	hasher        port.PasswordHasher
	refreshTokens port.RefreshTokenStore
	clock         port.Clock
}

func NewResetPasswordUseCase(
	users port.UserRepository,
	verifier port.VerificationTokenStore,
	hasher port.PasswordHasher,
	refreshTokens port.RefreshTokenStore,
	clock port.Clock,
) *ResetPasswordUseCase {
	return &ResetPasswordUseCase{users: users, verifier: verifier, hasher: hasher, refreshTokens: refreshTokens, clock: clock}
}

// Execute implements FR-AUTH-005: consumes the single-use reset token,
// changes the password, and revokes every other active session — a
// password reset is exactly the moment every existing refresh token
// should stop working, compromised or not.
func (uc *ResetPasswordUseCase) Execute(ctx context.Context, token, newPassword string) error {
	userID, err := uc.verifier.ConsumePasswordReset(ctx, token)
	if err != nil {
		return apperrors.ErrInvalidToken
	}

	if err := validatePasswordOrErr(newPassword); err != nil {
		return err
	}

	user, err := uc.users.FindByID(ctx, userID)
	if err != nil {
		return err
	}

	hash, err := uc.hasher.Hash(newPassword)
	if err != nil {
		return err
	}
	user.ChangePassword(hash, uc.clock.Now())
	if err := uc.users.Save(ctx, user); err != nil {
		return err
	}

	return uc.refreshTokens.RevokeAllForUser(ctx, user.ID)
}
