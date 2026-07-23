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
	"github.com/eventhub-id/eventhub-backend/services/payment-service/generated/sqlc"
	"github.com/eventhub-id/eventhub-backend/services/payment-service/internal/adapter/eventclient"
	paymentgrpc "github.com/eventhub-id/eventhub-backend/services/payment-service/internal/adapter/grpc"
	"github.com/eventhub-id/eventhub-backend/services/payment-service/internal/adapter/midtrans"
	"github.com/eventhub-id/eventhub-backend/services/payment-service/internal/adapter/nats"
	"github.com/eventhub-id/eventhub-backend/services/payment-service/internal/adapter/orderclient"
	paymentoutbox "github.com/eventhub-id/eventhub-backend/services/payment-service/internal/adapter/outbox"
	"github.com/eventhub-id/eventhub-backend/services/payment-service/internal/adapter/postgres"
	"github.com/eventhub-id/eventhub-backend/services/payment-service/internal/usecase"
)

// Config is payment-service's environment-bound configuration
// (pkg/config §MustLoad, 06-monorepo-structure.md §3.4).
type Config struct {
	DatabaseURL          string `env:"DATABASE_URL" envRequired:"true"`
	NATSURL              string `env:"NATS_URL" envDefault:"nats://localhost:4222"`
	TicketingServiceAddr string `env:"TICKETING_SERVICE_ADDR" envRequired:"true"`
	// EventServiceAddr feeds eventclient (FR-PAY-007's D+7 sweep needs
	// EndAt, FR-ORG-012's fee bearer needs FeeBearer) — same GetPublicEvent
	// RPC ticketing-service already calls, a second client rather than
	// piggybacking event-scoped data onto ticketing-service's Order-scoped
	// OrderInfo.
	EventServiceAddr string `env:"EVENT_SERVICE_ADDR" envRequired:"true"`
	// MidtransServerKey drives Core API Basic Auth (charge + refund) and
	// webhook signature verification alike — Midtrans has no separate
	// webhook secret to configure.
	MidtransServerKey    string `env:"MIDTRANS_SERVER_KEY" envRequired:"true"`
	MidtransIsProduction bool   `env:"MIDTRANS_IS_PRODUCTION" envDefault:"false"`
	GRPCPort             string `env:"GRPC_PORT" envDefault:":9004"`
	OTLPEndpoint         string `env:"OTLP_ENDPOINT" envDefault:""`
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
	Handler         *paymentgrpc.PaymentHandler
	ExpirePayments  *usecase.ExpirePaymentsUseCase
	PayoutSweep     *usecase.PayoutSweepUseCase
	Relay           *pkgoutbox.Relay
	ConsumeContexts []jetstream.ConsumeContext
	Shutdown        func(context.Context) error
}

func BuildApp(ctx context.Context, cfg Config) (*App, error) {
	pool, err := postgres.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("build app: %w", err)
	}

	orderClient, err := orderclient.Connect(cfg.TicketingServiceAddr)
	if err != nil {
		return nil, fmt.Errorf("dial ticketing-service: %w", err)
	}

	eventClient, err := eventclient.Connect(cfg.EventServiceAddr)
	if err != nil {
		return nil, fmt.Errorf("dial event-service: %w", err)
	}

	queries := sqlc.New(pool)
	paymentRepo := postgres.NewPaymentRepository(pool, queries)
	refundRepo := postgres.NewRefundRepository(queries)
	payoutRepo := postgres.NewPayoutRepository(queries)
	outboxStore := postgres.NewOutboxStore(queries)
	outboxPublisher := paymentoutbox.NewPublisher(pkgoutbox.NewPublisher(outboxStore))
	gateway := midtrans.New(cfg.MidtransServerKey, cfg.MidtransIsProduction)
	clock := clockAdapter{}

	initiatePaymentUC := usecase.NewInitiatePaymentUseCase(paymentRepo, orderClient, eventClient, gateway, clock)
	getPaymentUC := usecase.NewGetPaymentUseCase(paymentRepo)
	processWebhookUC := usecase.NewProcessWebhookUseCase(paymentRepo, orderClient, outboxPublisher, clock, cfg.MidtransServerKey)
	expirePaymentsUC := usecase.NewExpirePaymentsUseCase(paymentRepo, orderClient, outboxPublisher, clock)
	requestRefundUC := usecase.NewRequestRefundUseCase(paymentRepo, refundRepo, orderClient, gateway, outboxPublisher, clock)
	bulkRefundUC := usecase.NewBulkRefundUseCase(paymentRepo, refundRepo, orderClient, gateway, eventClient, payoutRepo, outboxPublisher, clock)
	payoutSweepUC := usecase.NewPayoutSweepUseCase(payoutRepo, paymentRepo, eventClient, outboxPublisher, clock)
	getPayoutUC := usecase.NewGetPayoutUseCase(payoutRepo)
	listPayoutsUC := usecase.NewListPayoutsUseCase(payoutRepo)
	holdPayoutUC := usecase.NewHoldPayoutUseCase(payoutRepo, eventClient)
	releasePayoutUC := usecase.NewReleasePayoutUseCase(payoutRepo)

	handler := paymentgrpc.NewPaymentHandler(initiatePaymentUC, getPaymentUC, processWebhookUC, requestRefundUC, getPayoutUC, listPayoutsUC, holdPayoutUC, releasePayoutUC)

	var relay *pkgoutbox.Relay
	natsPublisher, err := nats.Connect(cfg.NATSURL)
	if err == nil {
		relaySource := postgres.NewOutboxRelaySource(queries)
		relay = pkgoutbox.NewRelay(relaySource, natsPublisher, "eventhub.payment")
	}

	var consumeContexts []jetstream.ConsumeContext
	natsConsumer, err := nats.ConnectConsumer(cfg.NATSURL)
	if err != nil {
		return nil, fmt.Errorf("connect nats consumer: %w", err)
	}
	eventCancelledCC, err := natsConsumer.StartEventCancelledConsumer(ctx, func(ctx context.Context, p nats.EventCancelledPayload) error {
		return bulkRefundUC.Execute(ctx, p.EventID, p.Reason)
	})
	if err != nil {
		return nil, fmt.Errorf("start event-cancelled consumer: %w", err)
	}
	consumeContexts = append(consumeContexts, eventCancelledCC)

	return &App{
		Handler:         handler,
		ExpirePayments:  expirePaymentsUC,
		PayoutSweep:     payoutSweepUC,
		Relay:           relay,
		ConsumeContexts: consumeContexts,
		Shutdown: func(ctx context.Context) error {
			for _, cc := range consumeContexts {
				cc.Stop()
			}
			pool.Close()
			_ = eventClient.Close()
			return orderClient.Close()
		},
	}, nil
}
