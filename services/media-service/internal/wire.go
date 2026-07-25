// internal/wire.go — explicit dependency construction, no DI framework
// (07-backend-architecture.md §4).
package internal

import (
	"context"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"time"

	"github.com/eventhub-id/eventhub-backend/pkg/config"
	"github.com/eventhub-id/eventhub-backend/services/media-service/generated/sqlc"
	mediahttp "github.com/eventhub-id/eventhub-backend/services/media-service/internal/adapter/http"
	"github.com/eventhub-id/eventhub-backend/services/media-service/internal/adapter/postgres"
	"github.com/eventhub-id/eventhub-backend/services/media-service/internal/adapter/storage"
	"github.com/eventhub-id/eventhub-backend/services/media-service/internal/adapter/thumbnail"
	"github.com/eventhub-id/eventhub-backend/services/media-service/internal/usecase"
)

// Config is media-service's environment-bound configuration
// (pkg/config §MustLoad, 06-monorepo-structure.md §3.4). S3_*/PublicBaseURL
// have no real values yet — scaffolded, same posture as this pass's
// Midtrans integration; real credentials get filled in once a bucket
// provider (MinIO/R2/Spaces/S3) is chosen.
type Config struct {
	DatabaseURL     string `env:"DATABASE_URL" envRequired:"true"`
	HTTPPort        string `env:"HTTP_PORT" envDefault:":9008"`
	JWTPublicKeyPEM string `env:"JWT_PUBLIC_KEY_PEM" envRequired:"true"`
	OTLPEndpoint    string `env:"OTLP_ENDPOINT" envDefault:""`

	// Var names match Railway's "eventhub-storage" S3-compatible plugin
	// (AWS-SDK-conventional names, not this codebase's usual S3_* prefix)
	// so its variable references paste in unchanged.
	S3Endpoint      string `env:"AWS_ENDPOINT_URL" envDefault:""`
	S3Region        string `env:"AWS_DEFAULT_REGION" envDefault:"auto"`
	S3AccessKey     string `env:"AWS_ACCESS_KEY_ID" envDefault:""`
	S3SecretKey     string `env:"AWS_SECRET_ACCESS_KEY" envDefault:""`
	S3Bucket        string `env:"AWS_S3_BUCKET_NAME" envDefault:""`
	S3PublicBaseURL string `env:"AWS_S3_PUBLIC_BASE_URL" envDefault:""`
}

func LoadConfig() Config {
	return config.MustLoad[Config]()
}

type clockAdapter struct{}

func (clockAdapter) Now() time.Time { return time.Now() }

// App holds every constructed dependency for the service's lifetime.
type App struct {
	Handler  *mediahttp.Handler
	Shutdown func(context.Context) error
}

func BuildApp(ctx context.Context, cfg Config) (*App, error) {
	pool, err := postgres.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("build app: %w", err)
	}

	publicKey, err := parseRSAPublicKeyPEM(cfg.JWTPublicKeyPEM)
	if err != nil {
		return nil, fmt.Errorf("parse jwt public key: %w", err)
	}

	s3Client, err := storage.New(ctx, storage.Config{
		Endpoint:      cfg.S3Endpoint,
		Region:        cfg.S3Region,
		AccessKey:     cfg.S3AccessKey,
		SecretKey:     cfg.S3SecretKey,
		Bucket:        cfg.S3Bucket,
		PublicBaseURL: cfg.S3PublicBaseURL,
	})
	if err != nil {
		return nil, fmt.Errorf("build s3 client: %w", err)
	}

	queries := sqlc.New(pool)
	assetRepo := postgres.NewMediaAssetRepository(queries)
	thumbGen := thumbnail.New()
	clock := clockAdapter{}

	presignedUploadUC := usecase.NewPresignedUploadUseCase(s3Client, assetRepo, clock)
	proxiedUploadUC := usecase.NewProxiedUploadUseCase(s3Client, thumbGen, assetRepo, clock)

	handler := mediahttp.NewHandler(presignedUploadUC, proxiedUploadUC, publicKey)

	return &App{
		Handler: handler,
		Shutdown: func(ctx context.Context) error {
			pool.Close()
			return nil
		},
	}, nil
}

func parseRSAPublicKeyPEM(pemStr string) (*rsa.PublicKey, error) {
	block, _ := pem.Decode([]byte(pemStr))
	if block == nil {
		return nil, errors.New("wire: invalid PEM block for JWT public key")
	}
	pub, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("parse public key: %w", err)
	}
	rsaKey, ok := pub.(*rsa.PublicKey)
	if !ok {
		return nil, errors.New("wire: JWT public key is not RSA")
	}
	return rsaKey, nil
}
