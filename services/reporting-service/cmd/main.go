package main

import (
	"context"
	"net"
	"os"
	"os/signal"
	"syscall"

	"google.golang.org/grpc"

	"github.com/eventhub-id/eventhub-backend/pkg/grpcmiddleware"
	"github.com/eventhub-id/eventhub-backend/pkg/logger"
	"github.com/eventhub-id/eventhub-backend/pkg/telemetry"
	reportingv1 "github.com/eventhub-id/eventhub-backend/proto/eventhub/reporting/v1"
	internal "github.com/eventhub-id/eventhub-backend/services/reporting-service/internal"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log := logger.New("reporting-service")
	cfg := internal.LoadConfig()

	shutdownTelemetry := telemetry.Init(ctx, log, "reporting-service", cfg.OTLPEndpoint)
	defer shutdownTelemetry(ctx)

	app, err := internal.BuildApp(ctx, cfg)
	if err != nil {
		logger.Fatal(ctx, log, "failed to build app", "error", err)
	}
	defer app.Shutdown(ctx)

	server := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			grpcmiddleware.Recovery(),
			grpcmiddleware.Logging(log),
		),
		grpcmiddleware.ServerStatsHandler(),
	)
	reportingv1.RegisterReportingServiceServer(server, app.Handler)

	lis, err := net.Listen("tcp", cfg.GRPCPort)
	if err != nil {
		logger.Fatal(ctx, log, "failed to listen", "error", err, "port", cfg.GRPCPort)
	}

	go func() {
		log.Info("reporting-service listening", "port", cfg.GRPCPort)
		if err := server.Serve(lis); err != nil {
			logger.Fatal(ctx, log, "grpc server stopped", "error", err)
		}
	}()

	<-ctx.Done()
	log.Info("shutting down reporting-service")
	server.GracefulStop() // 12-Factor IX. Disposability — finish in-flight RPCs, stop accepting new ones
}
