// internal/wire.go — explicit dependency construction, no DI framework
// (07-backend-architecture.md §4).
package internal

import (
	"context"
	"fmt"
	"time"

	"github.com/nats-io/nats.go/jetstream"

	"github.com/eventhub-id/eventhub-backend/pkg/config"
	"github.com/eventhub-id/eventhub-backend/services/reporting-service/generated/sqlc"
	reportinggrpc "github.com/eventhub-id/eventhub-backend/services/reporting-service/internal/adapter/grpc"
	"github.com/eventhub-id/eventhub-backend/services/reporting-service/internal/adapter/nats"
	"github.com/eventhub-id/eventhub-backend/services/reporting-service/internal/adapter/postgres"
	"github.com/eventhub-id/eventhub-backend/services/reporting-service/internal/usecase"
)

// Config is reporting-service's environment-bound configuration
// (pkg/config §MustLoad, 06-monorepo-structure.md §3.4).
type Config struct {
	DatabaseURL  string `env:"DATABASE_URL" envRequired:"true"`
	NATSURL      string `env:"NATS_URL" envDefault:"nats://localhost:4222"`
	GRPCPort     string `env:"GRPC_PORT" envDefault:":9006"`
	OTLPEndpoint string `env:"OTLP_ENDPOINT" envDefault:""`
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
	Handler         *reportinggrpc.ReportingHandler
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

	queries := sqlc.New(pool)
	statsRepo := postgres.NewStatsRepository(pool, queries)
	clock := clockAdapter{}

	handlers := usecase.NewEventHandlers(statsRepo, clock)
	getEventReportUC := usecase.NewGetEventReportUseCase(statsRepo)
	getPlatformStatsUC := usecase.NewGetPlatformStatsUseCase(statsRepo)

	handler := reportinggrpc.NewReportingHandler(getEventReportUC, getPlatformStatsUC)

	var consumeContexts []jetstream.ConsumeContext

	eventCC, err := natsClient.StartEventPublishedConsumer(ctx, func(ctx context.Context, p nats.EventPublishedPayload) error {
		return handlers.HandleEventPublished(ctx, usecase.EventPublishedPayload{EventID: p.EventID, OrgID: p.OrgID})
	})
	if err != nil {
		return nil, fmt.Errorf("start event-published consumer: %w", err)
	}
	consumeContexts = append(consumeContexts, eventCC)

	paymentCC, err := natsClient.StartPaymentSucceededConsumer(ctx, func(ctx context.Context, p nats.PaymentSucceededPayload) error {
		return handlers.HandlePaymentSucceeded(ctx, usecase.PaymentSucceededPayload{
			PaymentID: p.PaymentID, OrderID: p.OrderID, EventID: p.EventID, UserID: p.UserID,
			GrossAmount: p.GrossAmount, PlatformFee: p.PlatformFee, GatewayFee: p.GatewayFee, Total: p.Total,
		})
	})
	if err != nil {
		return nil, fmt.Errorf("start payment-succeeded consumer: %w", err)
	}
	consumeContexts = append(consumeContexts, paymentCC)

	ticketCC, err := natsClient.StartTicketIssuedConsumer(ctx, func(ctx context.Context, p nats.TicketIssuedPayload) error {
		return handlers.HandleTicketIssued(ctx, usecase.TicketIssuedPayload{
			TicketID: p.TicketID, OrderID: p.OrderID, EventID: p.EventID, TicketTypeID: p.TicketTypeID, SeatID: p.SeatID, QRTokenHash: p.QRTokenHash,
		})
	})
	if err != nil {
		return nil, fmt.Errorf("start ticket-issued consumer: %w", err)
	}
	consumeContexts = append(consumeContexts, ticketCC)

	checkinCC, err := natsClient.StartCheckInRecordedConsumer(ctx, func(ctx context.Context, p nats.CheckInRecordedPayload) error {
		return handlers.HandleCheckInRecorded(ctx, usecase.CheckInRecordedPayload{
			TicketID: p.TicketID, EventID: p.EventID, CheckedInAt: p.CheckedInAt, StaffID: p.StaffID,
		})
	})
	if err != nil {
		return nil, fmt.Errorf("start checkin-recorded consumer: %w", err)
	}
	consumeContexts = append(consumeContexts, checkinCC)

	refundCC, err := natsClient.StartRefundCompletedConsumer(ctx, func(ctx context.Context, p nats.RefundCompletedPayload) error {
		return handlers.HandleRefundCompleted(ctx, usecase.RefundCompletedPayload{
			PaymentID: p.PaymentID, OrderID: p.OrderID, EventID: p.EventID, UserID: p.UserID, AmountIDR: p.AmountIDR, Reason: p.Reason,
		})
	})
	if err != nil {
		return nil, fmt.Errorf("start refund-completed consumer: %w", err)
	}
	consumeContexts = append(consumeContexts, refundCC)

	payoutCC, err := natsClient.StartPayoutFinalizedConsumer(ctx, func(ctx context.Context, p nats.PayoutFinalizedPayload) error {
		return handlers.HandlePayoutFinalized(ctx, usecase.PayoutFinalizedPayload{EventID: p.EventID, Status: p.Status})
	})
	if err != nil {
		return nil, fmt.Errorf("start payout-finalized consumer: %w", err)
	}
	consumeContexts = append(consumeContexts, payoutCC)

	return &App{
		Handler:         handler,
		ConsumeContexts: consumeContexts,
		Shutdown: func(ctx context.Context) error {
			for _, cc := range consumeContexts {
				cc.Stop()
			}
			pool.Close()
			return nil
		},
	}, nil
}
