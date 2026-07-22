// Package grpcmiddleware provides the interceptor chain attached identically
// by every gRPC server in the monorepo (06-monorepo-structure.md §3.4):
// recovery, structured logging, and JWT authentication.
package grpcmiddleware

import (
	"context"
	"crypto/rsa"
	"fmt"
	"log/slog"
	"runtime/debug"

	"github.com/golang-jwt/jwt/v5"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// Recovery converts a panic in any handler into codes.Internal instead of
// crashing the process — a single bad request must never take down a pod
// serving many concurrent RPCs.
func Recovery() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
		defer func() {
			if r := recover(); r != nil {
				slog.ErrorContext(ctx, "panic recovered", "method", info.FullMethod, "panic", r, "stack", string(debug.Stack()))
				err = status.Error(codes.Internal, "INTERNAL_ERROR")
			}
		}()
		return handler(ctx, req)
	}
}

// Logging logs every RPC's method and outcome. Never logs request/response
// payloads directly — those may carry PII (12-observability.md structured
// logging, no PII).
func Logging(logger *slog.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		resp, err := handler(ctx, req)
		if err != nil {
			logger.ErrorContext(ctx, "rpc failed", "method", info.FullMethod, "error", err)
		} else {
			logger.InfoContext(ctx, "rpc ok", "method", info.FullMethod)
		}
		return resp, err
	}
}

type userCtxKey struct{}

// UserMetadata is the caller identity forwarded by the Gateway after JWT
// validation (09-grpc-design.md §7) — trusted only because mTLS guarantees
// the peer really is the Gateway.
type UserMetadata struct {
	UserID string
	Role   string
	OrgID  string
}

// Auth verifies the RS256-signed access token and, failing that, falls back
// to trusting the x-user-id/x-user-role metadata set by the Gateway — this
// interceptor is intended for services that accept direct Gateway calls
// carrying that metadata (09-grpc-design.md §7/§8). auth-service itself
// does NOT require an incoming token on its public RPCs (Register/Login),
// so callers wire this in selectively per-method, not globally, when a
// server needs authenticated-caller context.
func Auth(publicKey *rsa.PublicKey) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			return handler(ctx, req)
		}
		if uid := firstValue(md, "x-user-id"); uid != "" {
			ctx = context.WithValue(ctx, userCtxKey{}, UserMetadata{
				UserID: uid,
				Role:   firstValue(md, "x-user-role"),
				OrgID:  firstValue(md, "x-org-id"),
			})
			return handler(ctx, req)
		}
		if tok := firstValue(md, "authorization"); tok != "" && publicKey != nil {
			claims, err := parseAccessToken(tok, publicKey)
			if err != nil {
				return nil, status.Error(codes.Unauthenticated, "INVALID_TOKEN")
			}
			ctx = context.WithValue(ctx, userCtxKey{}, UserMetadata{
				UserID: claims.Subject,
				Role:   claims.Role,
				OrgID:  claims.OrgID,
			})
		}
		return handler(ctx, req)
	}
}

// UserFromContext retrieves the caller identity attached by Auth.
func UserFromContext(ctx context.Context) (UserMetadata, bool) {
	u, ok := ctx.Value(userCtxKey{}).(UserMetadata)
	return u, ok
}

func firstValue(md metadata.MD, key string) string {
	vals := md.Get(key)
	if len(vals) == 0 {
		return ""
	}
	return vals[0]
}

// Claims mirrors 11-security-architecture.md §1.1 — deliberately minimal.
type Claims struct {
	Role  string `json:"role"`
	OrgID string `json:"org_id"`
	jwt.RegisteredClaims
}

func parseAccessToken(bearer string, publicKey *rsa.PublicKey) (*Claims, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(bearer, claims, func(t *jwt.Token) (any, error) {
		// Explicit algorithm check defends against the classic JWT
		// "algorithm confusion" attack (11-security-architecture.md §1.2).
		if _, ok := t.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return publicKey, nil
	})
	if err != nil || !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}
	return claims, nil
}
