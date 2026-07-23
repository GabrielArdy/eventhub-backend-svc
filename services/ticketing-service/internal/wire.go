// internal/wire.go — explicit dependency construction, no DI framework
// (07-backend-architecture.md §4).
package internal

import (
	"context"
	"fmt"
	"time"

	"github.com/eventhub-id/eventhub-backend/pkg/config"
	pkgoutbox "github.com/eventhub-id/eventhub-backend/pkg/outbox"
	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/generated/sqlc"
	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal/adapter/eventclient"
	ticketinggrpc "github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal/adapter/grpc"
	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal/adapter/nats"
	ticketingoutbox "github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal/adapter/outbox"
	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal/adapter/postgres"
	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal/usecase"
)

// Config is ticketing-service's environment-bound configuration
// (pkg/config §MustLoad, 06-monorepo-structure.md §3.4).
type Config struct {
	DatabaseURL     string `env:"DATABASE_URL" envRequired:"true"`
	NATSURL         string `env:"NATS_URL" envDefault:"nats://localhost:4222"`
	EventServiceAddr string `env:"EVENT_SERVICE_ADDR" envRequired:"true"`
	GRPCPort        string `env:"GRPC_PORT" envDefault:":9003"`
	OTLPEndpoint    string `env:"OTLP_ENDPOINT" envDefault:""`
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
	Handler       *ticketinggrpc.OrderHandler
	ExpireOrders  *usecase.ExpireOrdersUseCase
	Relay         *pkgoutbox.Relay
	Shutdown      func(context.Context) error
}

func BuildApp(ctx context.Context, cfg Config) (*App, error) {
	pool, err := postgres.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("build app: %w", err)
	}

	eventClient, err := eventclient.Connect(cfg.EventServiceAddr)
	if err != nil {
		return nil, fmt.Errorf("dial event-service: %w", err)
	}

	queries := sqlc.New(pool)
	orderRepo := postgres.NewOrderRepository(pool, queries)
	outboxStore := postgres.NewOutboxStore(queries)
	outboxPublisher := ticketingoutbox.NewPublisher(pkgoutbox.NewPublisher(outboxStore))
	clock := clockAdapter{}

	createOrderUC := usecase.NewCreateOrderUseCase(orderRepo, eventClient, outboxPublisher, clock)
	getOrderUC := usecase.NewGetOrderUseCase(orderRepo)
	expireOrdersUC := usecase.NewExpireOrdersUseCase(orderRepo, eventClient, outboxPublisher, clock)

	handler := ticketinggrpc.NewOrderHandler(createOrderUC, getOrderUC)

	var relay *pkgoutbox.Relay
	natsPublisher, err := nats.Connect(cfg.NATSURL)
	if err == nil {
		relaySource := postgres.NewOutboxRelaySource(queries)
		relay = pkgoutbox.NewRelay(relaySource, natsPublisher, "eventhub.ticketing")
	}

	return &App{
		Handler:      handler,
		ExpireOrders: expireOrdersUC,
		Relay:        relay,
		Shutdown: func(ctx context.Context) error {
			pool.Close()
			return eventClient.Close()
		},
	}, nil
}
