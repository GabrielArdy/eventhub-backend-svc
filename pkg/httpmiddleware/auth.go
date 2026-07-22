// Package httpmiddleware provides the Echo middleware attached to the API
// Gateway (06-monorepo-structure.md §3.4): JWT auth, request-id, and
// (later) rate-limiting/OpenAPI validation.
package httpmiddleware

import (
	"crypto/rsa"
	"fmt"
	"net/http"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
)

// Claims mirrors 11-security-architecture.md §1.1 — deliberately minimal,
// no email/name, since access tokens are transmitted on every request.
type Claims struct {
	Role  string `json:"role"`
	OrgID string `json:"org_id"`
	jwt.RegisteredClaims
}

// JWTAuth verifies the RS256-signed bearer token on every request. The
// explicit *jwt.SigningMethodRSA type assertion inside the key function is
// the standard mitigation for the JWT "algorithm confusion" attack — an
// attacker resubmitting alg:HS256 using the known RSA public key as an
// HMAC secret (11-security-architecture.md §1.2).
func JWTAuth(publicKey *rsa.PublicKey) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			tokenStr := extractBearerToken(c.Request())
			if tokenStr == "" {
				return echo.NewHTTPError(http.StatusUnauthorized, "MISSING_TOKEN")
			}

			claims := &Claims{}
			token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (any, error) {
				if _, ok := t.Method.(*jwt.SigningMethodRSA); !ok {
					return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
				}
				return publicKey, nil
			})
			if err != nil || !token.Valid {
				return echo.NewHTTPError(http.StatusUnauthorized, "INVALID_TOKEN")
			}

			c.Set("user_id", claims.Subject)
			c.Set("user_role", claims.Role)
			c.Set("org_id", claims.OrgID)
			return next(c)
		}
	}
}

func extractBearerToken(r *http.Request) string {
	const prefix = "Bearer "
	h := r.Header.Get("Authorization")
	if len(h) > len(prefix) && h[:len(prefix)] == prefix {
		return h[len(prefix):]
	}
	return ""
}
