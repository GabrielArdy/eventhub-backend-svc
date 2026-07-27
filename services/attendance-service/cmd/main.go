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
	attendancev1 "github.com/eventhub-id/eventhub-backend/proto/eventhub/attendance/v1"
	internal "github.com/eventhub-id/eventhub-backend/services/attendance-service/internal"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log := logger.New("attendance-service")
	cfg := internal.LoadConfig()

	shutdownTelemetry := telemetry.Init(ctx, log, "attendance-service", cfg.OTLPEndpoint)
	defer shutdownTelemetry(ctx)

	app, err := internal.BuildApp(ctx, cfg)
	if err != nil {
		logger.Fatal(ctx, log, "failed to build app", "error", err)
	}
	defer app.Shutdown(ctx)

	if app.Relay != nil {
		go app.Relay.Run(ctx)
	}

	server := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			grpcmiddleware.Recovery(),
			grpcmiddleware.Logging(log),
		),
		grpcmiddleware.ServerStatsHandler(),
	)
	attendancev1.RegisterAttendanceServiceServer(server, app.Handler)

	lis, err := net.Listen("tcp", cfg.GRPCPort)
	if err != nil {
		logger.Fatal(ctx, log, "failed to listen", "error", err, "port", cfg.GRPCPort)
	}

	go func() {
		log.Info("attendance-service listening", "port", cfg.GRPCPort)
		if err := server.Serve(lis); err != nil {
			logger.Fatal(ctx, log, "grpc server stopped", "error", err)
		}
	}()

	<-ctx.Done()
	log.Info("shutting down attendance-service")
	server.GracefulStop() // 12-Factor IX. Disposability — finish in-flight RPCs, stop accepting new ones
}
