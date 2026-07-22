package usecase

import (
	"context"
	"time"

	apperrors "github.com/eventhub-id/eventhub-backend/pkg/errors"
	"github.com/eventhub-id/eventhub-backend/services/auth-service/internal/port"
)

type RefreshTokenUseCase struct {
	users         port.UserRepository
	tokens        port.TokenSigner
	refreshTokens port.RefreshTokenStore
}

func NewRefreshTokenUseCase(users port.UserRepository, tokens port.TokenSigner, refreshTokens port.RefreshTokenStore) *RefreshTokenUseCase {
	return &RefreshTokenUseCase{users: users, tokens: tokens, refreshTokens: refreshTokens}
}

type RefreshTokenOutput struct {
	AccessToken  string
	RefreshToken string
	ExpiresIn    time.Duration
}

// Execute implements FR-AUTH-004's refresh flow: the presented token is
// always rotated (never reused), so a stolen-then-used token immediately
// invalidates itself for the legitimate holder too — a detectable signal,
// not silent persistence of the compromise.
func (uc *RefreshTokenUseCase) Execute(ctx context.Context, presentedToken string) (*RefreshTokenOutput, error) {
	userID, newToken, err := uc.refreshTokens.Rotate(ctx, presentedToken, 7*24*time.Hour)
	if err != nil {
		return nil, apperrors.ErrInvalidToken
	}

	user, err := uc.users.FindByID(ctx, userID)
	if err != nil {
		return nil, apperrors.ErrInvalidToken
	}

	orgID := ""
	if user.OrgID != nil {
		orgID = *user.OrgID
	}
	accessToken, expiresIn, err := uc.tokens.SignAccessToken(user.ID, user.Role, orgID)
	if err != nil {
		return nil, err
	}

	return &RefreshTokenOutput{
		AccessToken:  accessToken,
		RefreshToken: newToken,
		ExpiresIn:    expiresIn,
	}, nil
}
