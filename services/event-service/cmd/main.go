package main

import (
	"context"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"google.golang.org/grpc"

	"github.com/eventhub-id/eventhub-backend/pkg/grpcmiddleware"
	"github.com/eventhub-id/eventhub-backend/pkg/logger"
	"github.com/eventhub-id/eventhub-backend/pkg/telemetry"
	eventv1 "github.com/eventhub-id/eventhub-backend/proto/eventhub/event/v1"
	internal "github.com/eventhub-id/eventhub-backend/services/event-service/internal"
)

// saleWindowSweepInterval is FR-TKT-006's proactive sale-window close-out
// — this service's first-ever ticker, same durable-fallback idiom as
// payment-service/ticketing-service's existing sweeps. Tighter than a
// daily-granularity job since ticket-type off-sale visibility (browse,
// organizer views) is more time-sensitive, but still cheap: one indexed
// bulk UPDATE per tick.
const saleWindowSweepInterval = 5 * time.Minute

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log := logger.New("event-service")
	cfg := internal.LoadConfig()

	shutdownTelemetry := telemetry.Init(ctx, log, "event-service", cfg.OTLPEndpoint)
	defer shutdownTelemetry(ctx)

	app, err := internal.BuildApp(ctx, cfg)
	if err != nil {
		logger.Fatal(ctx, log, "failed to build app", "error", err)
	}
	defer app.Shutdown(ctx)

	if app.Relay != nil {
		go app.Relay.Run(ctx)
	}

	go func() {
		ticker := time.NewTicker(saleWindowSweepInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				n, err := app.CloseExpiredTicketTypes.Execute(ctx)
				if err != nil {
					log.Error("sale-window sweep failed", "error", err)
					continue
				}
				if n > 0 {
					log.Info("sale-window sweep", "closed", n)
				}
			}
		}
	}()

	server := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			grpcmiddleware.Recovery(),
			grpcmiddleware.Logging(log),
		),
		grpcmiddleware.ServerStatsHandler(),
	)
	eventv1.RegisterEventServiceServer(server, app.Handler)

	lis, err := net.Listen("tcp", cfg.GRPCPort)
	if err != nil {
		logger.Fatal(ctx, log, "failed to listen", "error", err, "port", cfg.GRPCPort)
	}

	go func() {
		log.Info("event-service listening", "port", cfg.GRPCPort)
		if err := server.Serve(lis); err != nil {
			logger.Fatal(ctx, log, "grpc server stopped", "error", err)
		}
	}()

	<-ctx.Done()
	log.Info("shutting down event-service")
	server.GracefulStop() // 12-Factor IX. Disposability — finish in-flight RPCs, stop accepting new ones
}
