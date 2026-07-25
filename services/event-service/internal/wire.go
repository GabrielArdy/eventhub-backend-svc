// internal/wire.go — explicit dependency construction, no DI framework
// (07-backend-architecture.md §4).
package internal

import (
	"context"
	"fmt"
	"time"

	"github.com/eventhub-id/eventhub-backend/pkg/config"
	pkgoutbox "github.com/eventhub-id/eventhub-backend/pkg/outbox"
	"github.com/eventhub-id/eventhub-backend/services/event-service/generated/sqlc"
	"github.com/eventhub-id/eventhub-backend/services/event-service/internal/adapter/geocode"
	eventgrpc "github.com/eventhub-id/eventhub-backend/services/event-service/internal/adapter/grpc"
	"github.com/eventhub-id/eventhub-backend/services/event-service/internal/adapter/nats"
	eventoutbox "github.com/eventhub-id/eventhub-backend/services/event-service/internal/adapter/outbox"
	"github.com/eventhub-id/eventhub-backend/services/event-service/internal/adapter/postgres"
	"github.com/eventhub-id/eventhub-backend/services/event-service/internal/usecase"
)

// Config is event-service's environment-bound configuration
// (pkg/config §MustLoad, 06-monorepo-structure.md §3.4).
type Config struct {
	DatabaseURL  string `env:"DATABASE_URL" envRequired:"true"`
	NATSURL      string `env:"NATS_URL" envDefault:"nats://localhost:4222"`
	GRPCPort     string `env:"GRPC_PORT" envDefault:":9002"`
	OTLPEndpoint string `env:"OTLP_ENDPOINT" envDefault:""`
	Timezone     string `env:"TZ" envDefault:"Asia/Jakarta"`
	// NominatimBaseURL defaults to the public OpenStreetMap instance for
	// local dev only — its 1 req/s usage policy makes it unsuitable for
	// production; production deployments must point this at a
	// self-hosted or commercial Nominatim-compatible instance.
	NominatimBaseURL string `env:"NOMINATIM_BASE_URL" envDefault:"https://nominatim.openstreetmap.org"`
	// GeocodeUserAgent identifies this backend to the geocoding provider —
	// Nominatim's usage policy requires it on every request.
	GeocodeUserAgent string `env:"GEOCODE_USER_AGENT" envDefault:"eventhub-backend/1.0"`
}

func LoadConfig() Config {
	return config.MustLoad[Config]()
}

// clockAdapter implements port.Clock — the real system clock, injected
// explicitly rather than called directly, so use cases stay testable with
// a fixed time (18-testing-architecture.md).
type clockAdapter struct{}

func (clockAdapter) Now() time.Time { return time.Now().In(loadTimezone()) }

func loadTimezone() *time.Location {
	tz, err := time.LoadLocation(config.MustLoad[Config]().Timezone)
	if err != nil {
		panic(fmt.Sprintf("failed to load timezone: %v", err))
	}
	return tz
}

// App holds every constructed dependency for the service's lifetime.
type App struct {
	Handler                 *eventgrpc.EventHandler
	CloseExpiredTicketTypes *usecase.CloseExpiredTicketTypesUseCase
	Relay                   *pkgoutbox.Relay
	Shutdown                func(context.Context) error
}

func BuildApp(ctx context.Context, cfg Config) (*App, error) {
	pool, err := postgres.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("build app: %w", err)
	}

	queries := sqlc.New(pool)
	eventRepo := postgres.NewEventRepository(pool, queries)
	outboxStore := postgres.NewOutboxStore(queries)
	outboxPublisher := eventoutbox.NewPublisher(pkgoutbox.NewPublisher(outboxStore))
	clock := clockAdapter{}

	createEventUC := usecase.NewCreateEventUseCase(eventRepo, clock)
	getEventUC := usecase.NewGetEventUseCase(eventRepo)
	listEventsUC := usecase.NewListEventsUseCase(eventRepo)
	updateEventUC := usecase.NewUpdateEventUseCase(eventRepo, clock)
	setLayoutUC := usecase.NewSetLayoutUseCase(eventRepo, clock)
	addTicketTypeUC := usecase.NewAddTicketTypeUseCase(eventRepo, outboxPublisher, clock)
	updateTicketTypeUC := usecase.NewUpdateTicketTypeUseCase(eventRepo, clock)
	publishEventUC := usecase.NewPublishEventUseCase(eventRepo, outboxPublisher, clock)
	cancelEventUC := usecase.NewCancelEventUseCase(eventRepo, outboxPublisher, clock)
	getPublicEventUC := usecase.NewGetPublicEventUseCase(eventRepo)
	reserveQuotaUC := usecase.NewReserveQuotaUseCase(eventRepo)
	releaseQuotaUC := usecase.NewReleaseQuotaUseCase(eventRepo)
	setFeeBearerUC := usecase.NewSetFeeBearerUseCase(eventRepo, clock)
	listPublishedUC := usecase.NewListPublishedEventsUseCase(eventRepo)
	closeExpiredTicketTypesUC := usecase.NewCloseExpiredTicketTypesUseCase(eventRepo)

	geocodeClient := geocode.New(cfg.NominatimBaseURL, cfg.GeocodeUserAgent)
	geocodeSearchUC := usecase.NewGeocodeSearchUseCase(geocodeClient)
	geocodeReverseUC := usecase.NewGeocodeReverseUseCase(geocodeClient)
	finalizeLayoutUC := usecase.NewFinalizeLayoutUseCase(eventRepo, outboxPublisher, clock)

	handler := eventgrpc.NewEventHandler(
		createEventUC, getEventUC, listEventsUC, updateEventUC,
		setLayoutUC, addTicketTypeUC, updateTicketTypeUC,
		publishEventUC, cancelEventUC,
		getPublicEventUC, reserveQuotaUC, releaseQuotaUC,
		setFeeBearerUC, listPublishedUC,
		geocodeSearchUC, geocodeReverseUC, finalizeLayoutUC,
	)

	var relay *pkgoutbox.Relay
	natsPublisher, err := nats.Connect(cfg.NATSURL)
	if err == nil {
		relaySource := postgres.NewOutboxRelaySource(queries)
		relay = pkgoutbox.NewRelay(relaySource, natsPublisher, "eventhub.event")
	}

	return &App{
		Handler:                 handler,
		CloseExpiredTicketTypes: closeExpiredTicketTypesUC,
		Relay:                   relay,
		Shutdown: func(ctx context.Context) error {
			pool.Close()
			return nil
		},
	}, nil
}
