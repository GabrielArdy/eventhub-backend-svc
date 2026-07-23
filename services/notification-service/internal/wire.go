// internal/wire.go — explicit dependency construction, no DI framework
// (07-backend-architecture.md §4).
package internal

import (
	"context"
	"fmt"
	"time"

	"github.com/nats-io/nats.go/jetstream"

	"github.com/eventhub-id/eventhub-backend/pkg/config"
	"github.com/eventhub-id/eventhub-backend/services/notification-service/generated/sqlc"
	"github.com/eventhub-id/eventhub-backend/services/notification-service/internal/adapter/authclient"
	"github.com/eventhub-id/eventhub-backend/services/notification-service/internal/adapter/email"
	notifgrpcadapter "github.com/eventhub-id/eventhub-backend/services/notification-service/internal/adapter/grpc"
	"github.com/eventhub-id/eventhub-backend/services/notification-service/internal/adapter/nats"
	"github.com/eventhub-id/eventhub-backend/services/notification-service/internal/adapter/postgres"
	"github.com/eventhub-id/eventhub-backend/services/notification-service/internal/adapter/push"
	"github.com/eventhub-id/eventhub-backend/services/notification-service/internal/usecase"
)

// Config is notification-service's environment-bound configuration
// (pkg/config §MustLoad, 06-monorepo-structure.md §3.4).
type Config struct {
	DatabaseURL     string `env:"DATABASE_URL" envRequired:"true"`
	NATSURL         string `env:"NATS_URL" envDefault:"nats://localhost:4222"`
	GRPCPort        string `env:"GRPC_PORT" envDefault:":9007"`
	OTLPEndpoint    string `env:"OTLP_ENDPOINT" envDefault:""`
	AuthServiceAddr string `env:"AUTH_SERVICE_ADDR" envRequired:"true"`
	AppBaseURL      string `env:"APP_BASE_URL" envDefault:"https://app.eventhub.id"`

	SMTPHost     string `env:"SMTP_HOST" envDefault:"localhost"`
	SMTPPort     string `env:"SMTP_PORT" envDefault:"1025"`
	SMTPUsername string `env:"SMTP_USERNAME" envDefault:""`
	SMTPPassword string `env:"SMTP_PASSWORD" envDefault:""`
	SMTPFrom     string `env:"SMTP_FROM" envDefault:"noreply@eventhub.id"`

	FCMServerKey string `env:"FCM_SERVER_KEY" envDefault:""`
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
	Handler         *notifgrpcadapter.NotificationHandler
	ConsumeContexts []jetstream.ConsumeContext
	Shutdown        func(context.Context) error
}

func BuildApp(ctx context.Context, cfg Config) (*App, error) {
	pool, err := postgres.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("build app: %w", err)
	}

	natsClient, err := nats.Connect(cfg.NATSURL)
	if err != nil {
		return nil, fmt.Errorf("connect nats: %w", err)
	}

	authClient, err := authclient.Connect(cfg.AuthServiceAddr)
	if err != nil {
		return nil, fmt.Errorf("connect auth-service: %w", err)
	}

	queries := sqlc.New(pool)
	notificationRepo := postgres.NewNotificationRepository(queries)
	deviceTokenRepo := postgres.NewDeviceTokenRepository(queries)
	clock := clockAdapter{}

	emailSender := email.NewSMTPSender(cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUsername, cfg.SMTPPassword, cfg.SMTPFrom)
	pushSender := push.NewFCMSender(cfg.FCMServerKey)

	dispatcher := usecase.NewDispatcher(notificationRepo, deviceTokenRepo, emailSender, pushSender, clock)
	handlers := usecase.NewEventHandlers(dispatcher, authClient, cfg.AppBaseURL)
	registerDeviceTokenUC := usecase.NewRegisterDeviceTokenUseCase(deviceTokenRepo)

	handler := notifgrpcadapter.NewNotificationHandler(registerDeviceTokenUC)

	var consumeContexts []jetstream.ConsumeContext

	userRegisteredCC, err := natsClient.StartUserRegisteredConsumer(ctx, func(ctx context.Context, p nats.UserRegisteredPayload) error {
		return handlers.HandleUserRegistered(ctx, usecase.UserRegisteredPayload{UserID: p.UserID, Email: p.Email, FullName: p.FullName, VerificationToken: p.VerificationToken})
	})
	if err != nil {
		return nil, fmt.Errorf("start user-registered consumer: %w", err)
	}
	consumeContexts = append(consumeContexts, userRegisteredCC)

	passwordResetCC, err := natsClient.StartPasswordResetRequestedConsumer(ctx, func(ctx context.Context, p nats.PasswordResetRequestedPayload) error {
		return handlers.HandlePasswordResetRequested(ctx, usecase.PasswordResetRequestedPayload{UserID: p.UserID, Email: p.Email, ResetToken: p.ResetToken})
	})
	if err != nil {
		return nil, fmt.Errorf("start password-reset-requested consumer: %w", err)
	}
	consumeContexts = append(consumeContexts, passwordResetCC)

	accountLockedCC, err := natsClient.StartAccountLockedConsumer(ctx, func(ctx context.Context, p nats.AccountLockedPayload) error {
		return handlers.HandleAccountLocked(ctx, usecase.AccountLockedPayload{UserID: p.UserID, Email: p.Email, LockedUntil: p.LockedUntil})
	})
	if err != nil {
		return nil, fmt.Errorf("start account-locked consumer: %w", err)
	}
	consumeContexts = append(consumeContexts, accountLockedCC)

	orgApprovedCC, err := natsClient.StartOrganizerApplicationApprovedConsumer(ctx, func(ctx context.Context, p nats.OrganizerApplicationApprovedPayload) error {
		return handlers.HandleOrganizerApplicationApproved(ctx, usecase.OrganizerApplicationApprovedPayload{UserID: p.UserID, Email: p.Email, OrgID: p.OrgID})
	})
	if err != nil {
		return nil, fmt.Errorf("start organizer-application-approved consumer: %w", err)
	}
	consumeContexts = append(consumeContexts, orgApprovedCC)

	orgRejectedCC, err := natsClient.StartOrganizerApplicationRejectedConsumer(ctx, func(ctx context.Context, p nats.OrganizerApplicationRejectedPayload) error {
		return handlers.HandleOrganizerApplicationRejected(ctx, usecase.OrganizerApplicationRejectedPayload{UserID: p.UserID, Email: p.Email, Reason: p.Reason})
	})
	if err != nil {
		return nil, fmt.Errorf("start organizer-application-rejected consumer: %w", err)
	}
	consumeContexts = append(consumeContexts, orgRejectedCC)

	paymentSucceededCC, err := natsClient.StartPaymentSucceededConsumer(ctx, func(ctx context.Context, p nats.PaymentSucceededPayload) error {
		return handlers.HandlePaymentSucceeded(ctx, usecase.PaymentSucceededPayload{
			PaymentID: p.PaymentID, OrderID: p.OrderID, EventID: p.EventID, UserID: p.UserID,
			GrossAmount: p.GrossAmount, PlatformFee: p.PlatformFee, GatewayFee: p.GatewayFee, Total: p.Total,
		})
	})
	if err != nil {
		return nil, fmt.Errorf("start payment-succeeded consumer: %w", err)
	}
	consumeContexts = append(consumeContexts, paymentSucceededCC)

	paymentExpiredCC, err := natsClient.StartPaymentExpiredConsumer(ctx, func(ctx context.Context, p nats.PaymentExpiredPayload) error {
		return handlers.HandlePaymentExpired(ctx, usecase.PaymentExpiredPayload{PaymentID: p.PaymentID, OrderID: p.OrderID, UserID: p.UserID})
	})
	if err != nil {
		return nil, fmt.Errorf("start payment-expired consumer: %w", err)
	}
	consumeContexts = append(consumeContexts, paymentExpiredCC)

	refundCompletedCC, err := natsClient.StartRefundCompletedConsumer(ctx, func(ctx context.Context, p nats.RefundCompletedPayload) error {
		return handlers.HandleRefundCompleted(ctx, usecase.RefundCompletedPayload{
			PaymentID: p.PaymentID, OrderID: p.OrderID, EventID: p.EventID, UserID: p.UserID, AmountIDR: p.AmountIDR, Reason: p.Reason,
		})
	})
	if err != nil {
		return nil, fmt.Errorf("start refund-completed consumer: %w", err)
	}
	consumeContexts = append(consumeContexts, refundCompletedCC)

	return &App{
		Handler:         handler,
		ConsumeContexts: consumeContexts,
		Shutdown: func(ctx context.Context) error {
			for _, cc := range consumeContexts {
				cc.Stop()
			}
			_ = authClient.Close()
			pool.Close()
			return nil
		},
	}, nil
}
