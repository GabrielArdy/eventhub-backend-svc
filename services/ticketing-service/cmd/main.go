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
	ticketingv1 "github.com/eventhub-id/eventhub-backend/proto/eventhub/ticketing/v1"
	internal "github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal"
)

// expirySweepInterval is how often the durable fallback for BR-TKT-001's
// 10-minute hold runs — standing in for the BullMQ delayed job described in
// 13-seat-reservation-module.md §7 (no job queue in this stack).
const expirySweepInterval = 30 * time.Second

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log := logger.New("ticketing-service")
	cfg := internal.LoadConfig()

	shutdownTelemetry := telemetry.Init(ctx, log, "ticketing-service", cfg.OTLPEndpoint)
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
		ticker := time.NewTicker(expirySweepInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				n, err := app.ExpireOrders.Execute(ctx)
				if err != nil {
					log.Error("order expiry sweep failed", "error", err)
					continue
				}
				if n > 0 {
					log.Info("order expiry sweep", "expired", n)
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
	ticketingv1.RegisterOrderServiceServer(server, app.Handler)
	ticketingv1.RegisterTicketServiceServer(server, app.TicketHandler)

	lis, err := net.Listen("tcp", cfg.GRPCPort)
	if err != nil {
		logger.Fatal(ctx, log, "failed to listen", "error", err, "port", cfg.GRPCPort)
	}

	go func() {
		log.Info("ticketing-service listening", "port", cfg.GRPCPort)
		if err := server.Serve(lis); err != nil {
			logger.Fatal(ctx, log, "grpc server stopped", "error", err)
		}
	}()

	<-ctx.Done()
	log.Info("shutting down ticketing-service")
	server.GracefulStop() // 12-Factor IX. Disposability — finish in-flight RPCs, stop accepting new ones
}
