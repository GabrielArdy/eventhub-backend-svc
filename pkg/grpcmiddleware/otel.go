package grpcmiddleware

import (
	"google.golang.org/grpc"

	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
)

// ServerStatsHandler creates a per-RPC span on the server side and, if the caller sent one,
// continues its trace — pass to grpc.NewServer(ServerStatsHandler()) alongside the existing
// Recovery/Logging/Auth unary interceptors. Pairs with ClientStatsHandler on the calling side;
// without both ends wired, spans exist per-service but never connect into one trace
// (pkg/telemetry.Init alone only sets up the exporter, it doesn't create or propagate spans).
func ServerStatsHandler() grpc.ServerOption {
	return grpc.StatsHandler(otelgrpc.NewServerHandler())
}

// ClientStatsHandler starts a child span for each outgoing RPC and injects trace context into
// the request metadata so the receiving ServerStatsHandler can continue the same trace — pass
// to grpc.NewClient(addr, ClientStatsHandler(), ...).
func ClientStatsHandler() grpc.DialOption {
	return grpc.WithStatsHandler(otelgrpc.NewClientHandler())
}
