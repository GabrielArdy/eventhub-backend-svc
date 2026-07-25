// internal/wire.go — explicit dependency construction, no DI framework
// (07-backend-architecture.md §4). Every dependency is a typed constructor
// parameter, visible at compile time; App is built once in main() and
// never accessed via a global.
package internal

import (
	"context"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"time"

	goredis "github.com/redis/go-redis/v9"

	"github.com/eventhub-id/eventhub-backend/pkg/config"
	pkgoutbox "github.com/eventhub-id/eventhub-backend/pkg/outbox"
	"github.com/eventhub-id/eventhub-backend/services/auth-service/generated/sqlc"
	authgrpc "github.com/eventhub-id/eventhub-backend/services/auth-service/internal/adapter/grpc"
	"github.com/eventhub-id/eventhub-backend/services/auth-service/internal/adapter/nats"
	authoutbox "github.com/eventhub-id/eventhub-backend/services/auth-service/internal/adapter/outbox"
	"github.com/eventhub-id/eventhub-backend/services/auth-service/internal/adapter/postgres"
	authredis "github.com/eventhub-id/eventhub-backend/services/auth-service/internal/adapter/redis"
	"github.com/eventhub-id/eventhub-backend/services/auth-service/internal/adapter/security"
	"github.com/eventhub-id/eventhub-backend/services/auth-service/internal/usecase"
)

// Config is auth-service's environment-bound configuration
// (pkg/config §MustLoad, 06-monorepo-structure.md §3.4).
type Config struct {
	DatabaseURL      string `env:"DATABASE_URL" envRequired:"true"`
	RedisURL         string `env:"REDIS_URL" envRequired:"true"`
	NATSURL          string `env:"NATS_URL" envDefault:"nats://localhost:4222"`
	JWTPrivateKeyPEM string `env:"JWT_PRIVATE_KEY_PEM" envRequired:"true"`
	GRPCPort         string `env:"GRPC_PORT" envDefault:":9001"`
	OTLPEndpoint     string `env:"OTLP_ENDPOINT" envDefault:""`
}

func LoadConfig() Config {
	return config.MustLoad[Config]()
}

// clockAdapter implements port.Clock — the real system clock, injected
// explicitly rather than called directly, so use cases stay testable with
// a fixed time (18-testing-architecture.md).
type clockAdapter struct{}

func (clockAdapter) Now() time.Time { return time.Now() }

// App holds every constructed dependency for the service's lifetime.
type App struct {
	Handler  *authgrpc.AuthHandler
	Relay    *pkgoutbox.Relay
	Shutdown func(context.Context) error
}

func BuildApp(ctx context.Context, cfg Config) (*App, error) {
	pool, err := postgres.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("build app: %w", err)
	}

	opt, err := goredis.ParseURL(cfg.RedisURL)
	if err != nil {
		return nil, fmt.Errorf("parse redis url: %w", err)
	}
	redisClient := goredis.NewClient(opt)

	privateKey, err := parseRSAPrivateKeyPEM(cfg.JWTPrivateKeyPEM)
	if err != nil {
		return nil, fmt.Errorf("parse jwt private key: %w", err)
	}

	queries := sqlc.New(pool)
	userRepo := postgres.NewUserRepository(queries)
	appRepo := postgres.NewOrganizerApplicationRepository(queries)
	outboxStore := postgres.NewOutboxStore(queries)
	outboxPublisher := authoutbox.NewPublisher(pkgoutbox.NewPublisher(outboxStore))

	hasher := security.NewPasswordHasher()
	tokenSigner := security.NewTokenSigner(privateKey)
	refreshTokens := authredis.NewRefreshTokenStore(redisClient)
	verifier := authredis.NewVerificationTokenStore(redisClient)
	clock := clockAdapter{}

	registerUC := usecase.NewRegisterUseCase(userRepo, hasher, verifier, outboxPublisher, clock)
	verifyEmailUC := usecase.NewVerifyEmailUseCase(userRepo, verifier, clock)
	loginUC := usecase.NewLoginUseCase(userRepo, hasher, tokenSigner, refreshTokens, outboxPublisher, clock)
	refreshTokenUC := usecase.NewRefreshTokenUseCase(userRepo, tokenSigner, refreshTokens)
	forgotPasswordUC := usecase.NewForgotPasswordUseCase(userRepo, verifier, outboxPublisher)
	resetPasswordUC := usecase.NewResetPasswordUseCase(userRepo, verifier, hasher, refreshTokens, clock)
	applyOrganizerUC := usecase.NewApplyOrganizerUseCase(userRepo, appRepo, outboxPublisher, clock)
	approveOrganizerUC := usecase.NewApproveOrganizerApplicationUseCase(userRepo, appRepo, outboxPublisher, clock)
	rejectOrganizerUC := usecase.NewRejectOrganizerApplicationUseCase(userRepo, appRepo, outboxPublisher, clock)
	getMeUC := usecase.NewGetMeUseCase(userRepo)
	updateMeUC := usecase.NewUpdateMeUseCase(userRepo, clock)
	unlockAccountUC := usecase.NewUnlockAccountUseCase(userRepo, clock)
	getUserBirthInfoUC := usecase.NewGetUserBirthInfoUseCase(userRepo)

	handler := authgrpc.NewAuthHandler(
		registerUC, verifyEmailUC, loginUC, refreshTokenUC,
		forgotPasswordUC, resetPasswordUC,
		applyOrganizerUC, approveOrganizerUC, rejectOrganizerUC,
		getMeUC, updateMeUC, unlockAccountUC, getUserBirthInfoUC,
	)

	var relay *pkgoutbox.Relay
	natsPublisher, err := nats.Connect(cfg.NATSURL)
	if err == nil {
		relaySource := postgres.NewOutboxRelaySource(queries)
		relay = pkgoutbox.NewRelay(relaySource, natsPublisher, "eventhub.auth")
	}

	return &App{
		Handler: handler,
		Relay:   relay,
		Shutdown: func(ctx context.Context) error {
			pool.Close()
			return redisClient.Close()
		},
	}, nil
}

// parseRSAPrivateKeyPEM parses a PKCS#1 or PKCS#8-encoded RSA private key
// PEM block, mounted as a Kubernetes Secret in production
// (11-security-architecture.md §5).
func parseRSAPrivateKeyPEM(pemStr string) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode([]byte(pemStr))
	if block == nil {
		return nil, errors.New("wire: invalid PEM block for JWT private key")
	}
	if key, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
		return key, nil
	}
	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("parse PKCS8 private key: %w", err)
	}
	key, ok := parsed.(*rsa.PrivateKey)
	if !ok {
		return nil, errors.New("wire: JWT private key is not RSA")
	}
	return key, nil
}
