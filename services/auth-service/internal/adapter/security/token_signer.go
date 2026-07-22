package security

import (
	"crypto/rsa"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/eventhub-id/eventhub-backend/services/auth-service/internal/domain"
	"github.com/eventhub-id/eventhub-backend/services/auth-service/internal/port"
)

const accessTokenTTL = 15 * time.Minute

// Claims mirrors 11-security-architecture.md §1.1 — deliberately minimal,
// no email/name, since access tokens are transmitted on every request.
type Claims struct {
	Role  string `json:"role"`
	OrgID string `json:"org_id"`
	jwt.RegisteredClaims
}

// TokenSigner mints RS256 access tokens. Only auth-service holds the
// private key — every other service verifies with the public key alone
// (11-security-architecture.md §1).
type TokenSigner struct {
	privateKey *rsa.PrivateKey
}

var _ port.TokenSigner = (*TokenSigner)(nil)

func NewTokenSigner(privateKey *rsa.PrivateKey) *TokenSigner {
	return &TokenSigner{privateKey: privateKey}
}

func (s *TokenSigner) SignAccessToken(userID domain.UserID, role domain.Role, orgID string) (string, time.Duration, error) {
	now := time.Now()
	claims := Claims{
		Role:  string(role),
		OrgID: orgID,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   string(userID),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(accessTokenTTL)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	signed, err := token.SignedString(s.privateKey)
	if err != nil {
		return "", 0, err
	}
	return signed, accessTokenTTL, nil
}
