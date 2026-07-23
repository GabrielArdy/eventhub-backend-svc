package usecase

import (
	"context"
	"time"

	apperrors "github.com/eventhub-id/eventhub-backend/pkg/errors"
	"github.com/eventhub-id/eventhub-backend/services/auth-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/auth-service/internal/port"
)

type LoginUseCase struct {
	users         port.UserRepository
	hasher        port.PasswordHasher
	tokens        port.TokenSigner
	refreshTokens port.RefreshTokenStore
	events        port.EventPublisher
	clock         port.Clock
	lockout       domain.LockoutPolicy
}

func NewLoginUseCase(
	users port.UserRepository,
	hasher port.PasswordHasher,
	tokens port.TokenSigner,
	refreshTokens port.RefreshTokenStore,
	events port.EventPublisher,
	clock port.Clock,
) *LoginUseCase {
	return &LoginUseCase{users: users, hasher: hasher, tokens: tokens, refreshTokens: refreshTokens, events: events, clock: clock}
}

type LoginInput struct {
	Email    string
	Password string
}

type LoginOutput struct {
	AccessToken  string
	RefreshToken string
	ExpiresIn    time.Duration
	UserID       string
	Role         string
}

// Execute implements FR-AUTH-003 (5 attempts / 30-minute rolling window ->
// 15-minute lockout + owner notification) and FR-AUTH-004 (15-minute
// access token + 7-day refresh token on success).
func (uc *LoginUseCase) Execute(ctx context.Context, in LoginInput) (*LoginOutput, error) {
	email, err := domain.NewEmail(in.Email)
	if err != nil {
		return nil, apperrors.ErrInvalidCredentials // never distinguish "bad format" from "wrong password" at login
	}

	user, err := uc.users.FindByEmail(ctx, email)
	if err != nil {
		return nil, apperrors.ErrInvalidCredentials // never leak whether the email is registered
	}

	now := uc.clock.Now()
	if err := user.CheckLoginAllowed(now); err != nil {
		if apperrors.Is(err, domain.ErrAccountLocked) {
			return nil, &apperrors.AccountLockedError{LockedUntil: *user.LockedUntil}
		}
		return nil, apperrors.ErrAccountNotVerified
	}

	if !uc.hasher.Verify(user.PasswordHash, in.Password) {
		attempts, lockedUntil := uc.lockout.NextState(user.FailedLoginAttempts, user.LastFailedLoginAt, now)
		user.RecordFailedLogin(now, attempts, lockedUntil)
		if err := uc.users.Save(ctx, user); err != nil {
			return nil, err
		}
		if lockedUntil != nil {
			_ = uc.events.Publish(ctx, domain.AccountLocked{
				UserID:      string(user.ID),
				Email:       email.String(),
				LockedUntil: lockedUntil.Format(time.RFC3339),
			})
			return nil, &apperrors.AccountLockedError{LockedUntil: *lockedUntil}
		}
		return nil, apperrors.ErrInvalidCredentials
	}

	user.RecordSuccessfulLogin(now)
	if err := uc.users.Save(ctx, user); err != nil {
		return nil, err
	}

	orgID := ""
	if user.OrgID != nil {
		orgID = *user.OrgID
	}
	accessToken, expiresIn, err := uc.tokens.SignAccessToken(user.ID, user.Role, orgID)
	if err != nil {
		return nil, err
	}
	refreshToken, err := uc.refreshTokens.Issue(ctx, user.ID, 7*24*time.Hour)
	if err != nil {
		return nil, err
	}

	return &LoginOutput{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    expiresIn,
		UserID:       string(user.ID),
		Role:         string(user.Role),
	}, nil
}
