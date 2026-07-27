package httpmiddleware

import (
	"github.com/labstack/echo/v4"

	"go.opentelemetry.io/contrib/instrumentation/github.com/labstack/echo/otelecho"
)

// OTel starts a root span for every inbound HTTP request — this is where a trace begins for
// requests entering through the Gateway (the only component that terminates public HTTP;
// every hop after this is a gRPC ClientStatsHandler/ServerStatsHandler pair from
// pkg/grpcmiddleware continuing the same trace). serviceName should be "gateway".
func OTel(serviceName string) echo.MiddlewareFunc {
	return otelecho.Middleware(serviceName)
}
