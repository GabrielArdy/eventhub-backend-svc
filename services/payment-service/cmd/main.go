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
	paymentv1 "github.com/eventhub-id/eventhub-backend/proto/eventhub/payment/v1"
	internal "github.com/eventhub-id/eventhub-backend/services/payment-service/internal"
)

// expirySweepInterval is how often the durable fallback for BR-PAY-001's
// payment-method TTL runs — standing in for the BullMQ delayed job
// described in 11-payment-module.md §4 (no job queue in this stack).
const expirySweepInterval = 30 * time.Second

// payoutSweepInterval is FR-PAY-007's D+7 automation — a daily-granularity
// job, so hourly polling is more than sufficient (same durable-fallback
// idiom as expirySweepInterval, no job queue in this stack).
const payoutSweepInterval = 1 * time.Hour

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log := logger.New("payment-service")
	cfg := internal.LoadConfig()

	shutdownTelemetry := telemetry.Init(ctx, log, "payment-service", cfg.OTLPEndpoint)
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
				n, err := app.ExpirePayments.Execute(ctx)
				if err != nil {
					log.Error("payment expiry sweep failed", "error", err)
					continue
				}
				if n > 0 {
					log.Info("payment expiry sweep", "expired", n)
				}
			}
		}
	}()

	go func() {
		ticker := time.NewTicker(payoutSweepInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				n, err := app.PayoutSweep.Execute(ctx)
				if err != nil {
					log.Error("payout sweep failed", "error", err)
					continue
				}
				if n > 0 {
					log.Info("payout sweep", "paid_out", n)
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
	paymentv1.RegisterPaymentServiceServer(server, app.Handler)

	lis, err := net.Listen("tcp", cfg.GRPCPort)
	if err != nil {
		logger.Fatal(ctx, log, "failed to listen", "error", err, "port", cfg.GRPCPort)
	}

	go func() {
		log.Info("payment-service listening", "port", cfg.GRPCPort)
		if err := server.Serve(lis); err != nil {
			logger.Fatal(ctx, log, "grpc server stopped", "error", err)
		}
	}()

	<-ctx.Done()
	log.Info("shutting down payment-service")
	server.GracefulStop() // 12-Factor IX. Disposability — finish in-flight RPCs, stop accepting new ones
}
