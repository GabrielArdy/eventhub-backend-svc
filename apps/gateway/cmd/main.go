// apps/gateway is the API Gateway — the only component that speaks
// REST/WebSocket to the outside world (06-monorepo-structure.md §3.1).
// This is a minimal shell: health check + JWT middleware wiring only.
// The full REST surface (api/gateway/openapi.yaml + oapi-codegen handlers,
// 08-api-design.md) is scaffolded per-endpoint as each backend service
// lands, starting with auth-service's /auth/* routes.
package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/labstack/echo/v4"

	"github.com/eventhub-id/eventhub-backend/pkg/config"
	"github.com/eventhub-id/eventhub-backend/pkg/logger"
)

type Config struct {
	HTTPPort string `env:"HTTP_PORT" envDefault:":8080"`
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log := logger.New("gateway")
	cfg := config.MustLoad[Config]()

	e := echo.New()
	e.HideBanner = true

	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]any{
			"success": true,
			"data":    map[string]string{"status": "ok"},
		})
	})

	go func() {
		log.Info("gateway listening", "port", cfg.HTTPPort)
		if err := e.Start(cfg.HTTPPort); err != nil && err != http.ErrServerClosed {
			logger.Fatal(ctx, log, "gateway server stopped", "error", err)
		}
	}()

	<-ctx.Done()
	log.Info("shutting down gateway")
	_ = e.Shutdown(ctx)
}
