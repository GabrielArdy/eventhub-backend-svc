// internal/wire.go — explicit dependency construction, no DI framework
// (07-backend-architecture.md §4).
package internal

import (
	"context"
	"fmt"
	"time"

	goredis "github.com/redis/go-redis/v9"

	"github.com/eventhub-id/eventhub-backend/pkg/config"
	pkgoutbox "github.com/eventhub-id/eventhub-backend/pkg/outbox"
	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/generated/sqlc"
	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal/adapter/eventclient"
	ticketinggrpc "github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal/adapter/grpc"
	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal/adapter/nats"
	ticketingoutbox "github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal/adapter/outbox"
	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal/adapter/postgres"
	ticketingredis "github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal/adapter/redis"
	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal/adapter/security"
	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal/usecase"
)

// Config is ticketing-service's environment-bound configuration
// (pkg/config §MustLoad, 06-monorepo-structure.md §3.4).
type Config struct {
	DatabaseURL      string `env:"DATABASE_URL" envRequired:"true"`
	RedisURL         string `env:"REDIS_URL" envRequired:"true"`
	NATSURL          string `env:"NATS_URL" envDefault:"nats://localhost:4222"`
	EventServiceAddr string `env:"EVENT_SERVICE_ADDR" envRequired:"true"`
	TicketQRSecret   string `env:"TICKET_QR_SECRET" envRequired:"true"`
	GRPCPort         string `env:"GRPC_PORT" envDefault:":9003"`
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
	Handler       *ticketinggrpc.OrderHandler
	TicketHandler *ticketinggrpc.TicketHandler
	ExpireOrders  *usecase.ExpireOrdersUseCase
	Relay         *pkgoutbox.Relay
	Shutdown      func(context.Context) error
}

func BuildApp(ctx context.Context, cfg Config) (*App, error) {
	pool, err := postgres.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("build app: %w", err)
	}

	redisOpt, err := goredis.ParseURL(cfg.RedisURL)
	if err != nil {
		return nil, fmt.Errorf("parse redis url: %w", err)
	}
	redisClient := goredis.NewClient(redisOpt)

	eventClient, err := eventclient.Connect(cfg.EventServiceAddr)
	if err != nil {
		return nil, fmt.Errorf("dial event-service: %w", err)
	}

	queries := sqlc.New(pool)
	orderRepo := postgres.NewOrderRepository(pool, queries)
	seatRepo := postgres.NewSeatRepository(pool, queries)
	ticketRepo := postgres.NewTicketRepository(pool, queries)
	seatLockCache := ticketingredis.NewSeatLockCache(redisClient)
	qrSigner := security.NewQRSigner(cfg.TicketQRSecret)
	outboxStore := postgres.NewOutboxStore(queries)
	outboxPublisher := ticketingoutbox.NewPublisher(pkgoutbox.NewPublisher(outboxStore))
	clock := clockAdapter{}

	seatLocker := usecase.NewSeatLocker(seatLockCache, seatRepo, clock)
	createOrderUC := usecase.NewCreateOrderUseCase(orderRepo, eventClient, seatRepo, seatLocker, outboxPublisher, clock)
	getOrderUC := usecase.NewGetOrderUseCase(orderRepo)
	getSeatMapUC := usecase.NewGetSeatMapUseCase(eventClient, seatRepo)
	expireOrdersUC := usecase.NewExpireOrdersUseCase(orderRepo, eventClient, seatLocker, outboxPublisher, clock)
	confirmOrderPaidUC := usecase.NewConfirmOrderPaidUseCase(orderRepo, seatRepo, ticketRepo, qrSigner, outboxPublisher, clock)
	cancelOrderUC := usecase.NewCancelOrderUseCase(orderRepo, eventClient, seatLocker, outboxPublisher, clock)
	refundOrderUC := usecase.NewRefundOrderUseCase(orderRepo, ticketRepo, eventClient, clock)
	listMyTicketsUC := usecase.NewListMyTicketsUseCase(ticketRepo)
	getTicketUC := usecase.NewGetTicketUseCase(ticketRepo)

	handler := ticketinggrpc.NewOrderHandler(createOrderUC, getOrderUC, getSeatMapUC, confirmOrderPaidUC, cancelOrderUC, refundOrderUC)
	ticketHandler := ticketinggrpc.NewTicketHandler(listMyTicketsUC, getTicketUC)

	var relay *pkgoutbox.Relay
	natsPublisher, err := nats.Connect(cfg.NATSURL)
	if err == nil {
		relaySource := postgres.NewOutboxRelaySource(queries)
		relay = pkgoutbox.NewRelay(relaySource, natsPublisher, "eventhub.ticketing")
	}

	return &App{
		Handler:       handler,
		TicketHandler: ticketHandler,
		ExpireOrders:  expireOrdersUC,
		Relay:         relay,
		Shutdown: func(ctx context.Context) error {
			pool.Close()
			_ = redisClient.Close()
			return eventClient.Close()
		},
	}, nil
}
