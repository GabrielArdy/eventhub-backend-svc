// apps/gateway is the API Gateway — the only component that speaks
// REST/WebSocket to the outside world (06-monorepo-structure.md §3.1).
// The public REST surface is generated from api/gateway/openapi.yaml
// (08-api-design.md); handlers are added per-endpoint as each backend
// service lands. /auth/* and /organizer/events/* are complete slices.
package main

import (
	"context"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	"github.com/eventhub-id/eventhub-backend/pkg/config"
	"github.com/eventhub-id/eventhub-backend/pkg/httpmiddleware"
	"github.com/eventhub-id/eventhub-backend/pkg/logger"
	"github.com/eventhub-id/eventhub-backend/pkg/telemetry"

	generated "github.com/eventhub-id/eventhub-backend/apps/gateway/generated/openapi"
	gatewaynats "github.com/eventhub-id/eventhub-backend/apps/gateway/internal/adapter/nats"
	"github.com/eventhub-id/eventhub-backend/apps/gateway/internal/docs"
	"github.com/eventhub-id/eventhub-backend/apps/gateway/internal/grpcclient"
	"github.com/eventhub-id/eventhub-backend/apps/gateway/internal/handler"
	"github.com/eventhub-id/eventhub-backend/apps/gateway/internal/mediaclient"
	appmiddleware "github.com/eventhub-id/eventhub-backend/apps/gateway/internal/middleware"
	gatewayws "github.com/eventhub-id/eventhub-backend/apps/gateway/internal/websocket"
)

type Config struct {
	HTTPPort                string `env:"HTTP_PORT" envDefault:":8080"`
	AuthServiceAddr         string `env:"AUTH_SERVICE_ADDR" envRequired:"true"`
	EventServiceAddr        string `env:"EVENT_SERVICE_ADDR" envRequired:"true"`
	TicketingServiceAddr    string `env:"TICKETING_SERVICE_ADDR" envRequired:"true"`
	PaymentServiceAddr      string `env:"PAYMENT_SERVICE_ADDR" envRequired:"true"`
	AttendanceServiceAddr   string `env:"ATTENDANCE_SERVICE_ADDR" envRequired:"true"`
	ReportingServiceAddr    string `env:"REPORTING_SERVICE_ADDR" envRequired:"true"`
	NotificationServiceAddr string `env:"NOTIFICATION_SERVICE_ADDR" envRequired:"true"`
	// MediaServiceURL is a plain HTTP base URL, not a gRPC address —
	// media-service has no gRPC surface at all (03-file-upload-service.md).
	MediaServiceURL string `env:"MEDIA_SERVICE_URL" envRequired:"true"`
	JWTPublicKeyPEM string `env:"JWT_PUBLIC_KEY_PEM" envRequired:"true"`
	// NATSURL feeds the WebSocket hub only (internal/websocket) — the
	// gateway has no domain logic of its own that needs NATS, purely
	// fan-out to connected clients (FR-ORG-011, FR-SEAT-001/003, FR-ATT-004).
	NATSURL string `env:"NATS_URL" envDefault:"nats://localhost:4222"`
	// EnableAPIDocs gates the self-hosted Swagger UI (/docs) and raw spec
	// (/openapi.yaml) — on by default since this is the public REST
	// contract anyway (not internal-only), but left as a real toggle for
	// deployments that want it off.
	EnableAPIDocs bool `env:"ENABLE_API_DOCS" envDefault:"true"`
	// AllowedOrigins is the CORS allow-list for the public REST/WebSocket
	// surface — comma-separated. Must be explicit origins (no "*"): requests
	// carry credentials (cookies/Authorization), and browsers reject a
	// wildcard Allow-Origin when Allow-Credentials is true.
	AllowedOrigins []string `env:"CORS_ALLOWED_ORIGINS" envSeparator:"," envDefault:"http://localhost:3000"`
	// OTLPEndpoint mirrors every backend service's own field (pkg/telemetry.Init) — empty
	// means tracing stays off rather than failing startup.
	OTLPEndpoint string `env:"OTLP_ENDPOINT" envDefault:""`
}

// serverHandler composes every per-resource handler into the single
// StrictServerInterface oapi-codegen generates from the whole spec — the
// method sets don't overlap, so embedding all seven satisfies it via
// promotion without a combined handler package.
type serverHandler struct {
	*handler.AuthHandler
	*handler.EventHandler
	*handler.OrderHandler
	*handler.PaymentHandler
	*handler.TicketHandler
	*handler.AttendanceHandler
	*handler.ReportingHandler
	*handler.NotificationHandler
	*handler.MediaHandler
}

var _ generated.StrictServerInterface = (*serverHandler)(nil)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log := logger.New("gateway")
	cfg := config.MustLoad[Config]()

	shutdownTelemetry := telemetry.Init(ctx, log, "gateway", cfg.OTLPEndpoint)
	defer shutdownTelemetry(ctx)

	publicKey, err := parseRSAPublicKeyPEM(cfg.JWTPublicKeyPEM)
	if err != nil {
		logger.Fatal(ctx, log, "invalid JWT public key", "error", err)
	}

	authClient, err := grpcclient.NewAuthServiceClient(cfg.AuthServiceAddr)
	if err != nil {
		logger.Fatal(ctx, log, "failed to dial auth-service", "error", err)
	}
	defer authClient.Close()

	eventClient, err := grpcclient.NewEventServiceClient(cfg.EventServiceAddr)
	if err != nil {
		logger.Fatal(ctx, log, "failed to dial event-service", "error", err)
	}
	defer eventClient.Close()

	orderClient, err := grpcclient.NewOrderServiceClient(cfg.TicketingServiceAddr)
	if err != nil {
		logger.Fatal(ctx, log, "failed to dial ticketing-service", "error", err)
	}
	defer orderClient.Close()

	paymentClient, err := grpcclient.NewPaymentServiceClient(cfg.PaymentServiceAddr)
	if err != nil {
		logger.Fatal(ctx, log, "failed to dial payment-service", "error", err)
	}
	defer paymentClient.Close()

	ticketClient, err := grpcclient.NewTicketServiceClient(cfg.TicketingServiceAddr)
	if err != nil {
		logger.Fatal(ctx, log, "failed to dial ticketing-service (tickets)", "error", err)
	}
	defer ticketClient.Close()

	attendanceClient, err := grpcclient.NewAttendanceServiceClient(cfg.AttendanceServiceAddr)
	if err != nil {
		logger.Fatal(ctx, log, "failed to dial attendance-service", "error", err)
	}
	defer attendanceClient.Close()

	reportingClient, err := grpcclient.NewReportingServiceClient(cfg.ReportingServiceAddr)
	if err != nil {
		logger.Fatal(ctx, log, "failed to dial reporting-service", "error", err)
	}
	defer reportingClient.Close()

	notificationClient, err := grpcclient.NewNotificationServiceClient(cfg.NotificationServiceAddr)
	if err != nil {
		logger.Fatal(ctx, log, "failed to dial notification-service", "error", err)
	}
	defer notificationClient.Close()

	mediaClient := mediaclient.New(cfg.MediaServiceURL)

	si := &serverHandler{
		AuthHandler:         handler.NewAuthHandler(authClient),
		EventHandler:        handler.NewEventHandler(eventClient),
		OrderHandler:        handler.NewOrderHandler(orderClient),
		PaymentHandler:      handler.NewPaymentHandler(paymentClient),
		TicketHandler:       handler.NewTicketHandler(ticketClient, orderClient, eventClient, authClient),
		AttendanceHandler:   handler.NewAttendanceHandler(attendanceClient),
		ReportingHandler:    handler.NewReportingHandler(reportingClient),
		NotificationHandler: handler.NewNotificationHandler(notificationClient),
		MediaHandler:        handler.NewMediaHandler(mediaClient),
	}
	strictHandler := generated.NewStrictHandler(si, []generated.StrictMiddlewareFunc{
		appmiddleware.JWTAuthForOperations(publicKey),
	})

	e := echo.New()
	e.HideBanner = true
	e.HTTPErrorHandler = envelopeErrorHandler
	e.Use(httpmiddleware.OTel("gateway"))
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins:     cfg.AllowedOrigins,
		AllowMethods:     []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete},
		AllowHeaders:     []string{echo.HeaderAuthorization, echo.HeaderContentType},
		AllowCredentials: true,
	}))

	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]any{
			"success": true,
			"data":    map[string]string{"status": "ok"},
		})
	})

	api := e.Group("/api/v1")
	generated.RegisterHandlers(api, strictHandler)

	if cfg.EnableAPIDocs {
		docs.Register(e)
		log.Info("API docs enabled", "path", "/docs")
	}

	natsClient, err := gatewaynats.Connect(cfg.NATSURL)
	if err != nil {
		logger.Fatal(ctx, log, "failed to connect to NATS", "error", err)
	}
	hub := gatewayws.NewHub()
	bridge := gatewayws.NewBridge(hub, natsClient, eventClient, reportingClient)
	consumeContexts, err := bridge.Start(ctx)
	if err != nil {
		logger.Fatal(ctx, log, "failed to start websocket bridge consumers", "error", err)
	}
	defer func() {
		for _, cc := range consumeContexts {
			cc.Stop()
		}
	}()
	wsHandler := gatewayws.NewHandler(hub, publicKey, eventClient)
	e.GET("/ws", func(c echo.Context) error { return wsHandler.Serve(c) })

	go func() {
		log.Info("gateway listening", "port", cfg.HTTPPort)
		if err := e.Start(cfg.HTTPPort); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Fatal(ctx, log, "gateway server stopped", "error", err)
		}
	}()

	<-ctx.Done()
	log.Info("shutting down gateway")
	_ = e.Shutdown(ctx)
}

// envelopeErrorHandler renders every error (validation/binding failures,
// panics recovered by Echo's own recover middleware, and the
// echo.NewHTTPError values our handlers build for uncategorized backend
// errors) in the {success:false,error:{code,message}} envelope
// (08-api-design.md §1), instead of Echo's default {"message": "..."}.
func envelopeErrorHandler(err error, c echo.Context) {
	if c.Response().Committed {
		return
	}

	status := http.StatusInternalServerError
	code := "INTERNAL_ERROR"
	message := "Something went wrong."

	var he *echo.HTTPError
	if errors.As(err, &he) {
		status = he.Code
		if body, ok := he.Message.(generated.ErrorResponse); ok {
			// Already a fully-formed envelope (built by our own handlers
			// or JWTAuthForOperations) — pass it through unchanged.
			_ = c.JSON(status, body)
			return
		}
		message = fmt.Sprint(he.Message)
		code = codeForStatus(status)
	}

	_ = c.JSON(status, map[string]any{
		"success": false,
		"error":   map[string]string{"code": code, "message": message},
	})
}

func codeForStatus(status int) string {
	switch status {
	case http.StatusBadRequest:
		return "VALIDATION_ERROR"
	case http.StatusUnauthorized:
		return "MISSING_TOKEN"
	case http.StatusNotFound:
		return "NOT_FOUND"
	case http.StatusServiceUnavailable:
		return "SERVICE_UNAVAILABLE"
	default:
		return "INTERNAL_ERROR"
	}
}

func parseRSAPublicKeyPEM(pemStr string) (*rsa.PublicKey, error) {
	block, _ := pem.Decode([]byte(pemStr))
	if block == nil {
		return nil, fmt.Errorf("invalid PEM block for JWT public key")
	}
	pub, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("parse public key: %w", err)
	}
	rsaKey, ok := pub.(*rsa.PublicKey)
	if !ok {
		return nil, fmt.Errorf("JWT public key is not RSA")
	}
	return rsaKey, nil
}
