// Command media-service is a thin, centralized file-upload service
// (03-file-upload-service.md) — the first backend service in this
// monorepo with no gRPC surface at all, HTTP-only (Echo), no NATS relay
// (it publishes no domain events; it is a leaf).
package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/labstack/echo/v4"

	"github.com/eventhub-id/eventhub-backend/pkg/logger"
	"github.com/eventhub-id/eventhub-backend/pkg/telemetry"
	internal "github.com/eventhub-id/eventhub-backend/services/media-service/internal"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log := logger.New("media-service")
	cfg := internal.LoadConfig()

	shutdownTelemetry := telemetry.Init(ctx, log, "media-service", cfg.OTLPEndpoint)
	defer shutdownTelemetry(ctx)

	app, err := internal.BuildApp(ctx, cfg)
	if err != nil {
		logger.Fatal(ctx, log, "failed to build app", "error", err)
	}
	defer app.Shutdown(ctx)

	e := echo.New()
	e.HideBanner = true
	app.Handler.Register(e)

	go func() {
		log.Info("media-service listening", "port", cfg.HTTPPort)
		if err := e.Start(cfg.HTTPPort); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Fatal(ctx, log, "media-service server stopped", "error", err)
		}
	}()

	<-ctx.Done()
	log.Info("shutting down media-service")
	_ = e.Shutdown(ctx)
}
