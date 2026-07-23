// internal/wire.go — explicit dependency construction, no DI framework
// (07-backend-architecture.md §4).
package internal

import (
	"context"
	"fmt"
	"time"

	"github.com/nats-io/nats.go/jetstream"

	"github.com/eventhub-id/eventhub-backend/pkg/config"
	pkgoutbox "github.com/eventhub-id/eventhub-backend/pkg/outbox"
	"github.com/eventhub-id/eventhub-backend/services/attendance-service/generated/sqlc"
	attendancegrpc "github.com/eventhub-id/eventhub-backend/services/attendance-service/internal/adapter/grpc"
	"github.com/eventhub-id/eventhub-backend/services/attendance-service/internal/adapter/nats"
	attendanceoutbox "github.com/eventhub-id/eventhub-backend/services/attendance-service/internal/adapter/outbox"
	"github.com/eventhub-id/eventhub-backend/services/attendance-service/internal/adapter/postgres"
	"github.com/eventhub-id/eventhub-backend/services/attendance-service/internal/usecase"
)

// Config is attendance-service's environment-bound configuration
// (pkg/config §MustLoad, 06-monorepo-structure.md §3.4).
type Config struct {
	DatabaseURL  string `env:"DATABASE_URL" envRequired:"true"`
	NATSURL      string `env:"NATS_URL" envDefault:"nats://localhost:4222"`
	GRPCPort     string `env:"GRPC_PORT" envDefault:":9005"`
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
	Handler        *attendancegrpc.AttendanceHandler
	Relay          *pkgoutbox.Relay
	TicketIssuedCC jetstream.ConsumeContext
	Shutdown       func(context.Context) error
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
	ticketRepo := postgres.NewTicketValidityRepository(pool, queries)
	outboxStore := postgres.NewOutboxStore(queries)
	outboxPublisher := attendanceoutbox.NewPublisher(pkgoutbox.NewPublisher(outboxStore))
	clock := clockAdapter{}

	validateTicketUC := usecase.NewValidateTicketUseCase(ticketRepo, outboxPublisher, clock)
	handleTicketIssuedUC := usecase.NewHandleTicketIssuedUseCase(ticketRepo, clock)

	handler := attendancegrpc.NewAttendanceHandler(validateTicketUC)

	relaySource := postgres.NewOutboxRelaySource(queries)
	relay := pkgoutbox.NewRelay(relaySource, natsClient, "eventhub.attendance")

	consumeCtx, err := natsClient.StartTicketIssuedConsumer(ctx, func(ctx context.Context, payload nats.TicketIssuedPayload) error {
		return handleTicketIssuedUC.Execute(ctx, usecase.TicketIssuedPayload{
			TicketID:     payload.TicketID,
			OrderID:      payload.OrderID,
			EventID:      payload.EventID,
			TicketTypeID: payload.TicketTypeID,
			SeatID:       payload.SeatID,
			QRTokenHash:  payload.QRTokenHash,
		})
	})
	if err != nil {
		return nil, fmt.Errorf("start ticket-issued consumer: %w", err)
	}

	return &App{
		Handler:        handler,
		Relay:          relay,
		TicketIssuedCC: consumeCtx,
		Shutdown: func(ctx context.Context) error {
			consumeCtx.Stop()
			pool.Close()
			return nil
		},
	}, nil
}
