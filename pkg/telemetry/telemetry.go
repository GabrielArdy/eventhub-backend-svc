// Package telemetry sets up OpenTelemetry tracing for a service with a
// one-line Init(serviceName) call (06-monorepo-structure.md §3.4,
// 12-observability.md — Distributed Tracing Strategy).
package telemetry

import (
	"context"
	"log/slog"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
)

// Init wires a batched OTLP-gRPC trace exporter and installs it as the
// global tracer provider. If otlpEndpoint is empty, tracing is a no-op
// (local dev without a collector) rather than failing startup.
//
// Always logs its outcome — this used to be silent either way, which made
// "is tracing actually connected" undiagnosable from Railway's log viewer
// alone. Check for "otel tracing enabled" (or "disabled"/"failed") in each
// service's startup log right after a deploy.
//
// Note what this does NOT confirm: only that the OTLP exporter was built
// and the global tracer provider was installed. otlptracegrpc uses a lazy
// gRPC connection (same as every other grpc.NewClient in this repo) and a
// batched, fire-and-forget exporter (sdktrace.WithBatcher) — a bad
// endpoint/unreachable collector still logs "enabled" here and then drops
// spans silently in the background. This log line rules out "OTLP_ENDPOINT
// wasn't set" and "malformed endpoint string" — it does NOT rule out
// "collector is unreachable" or "collector isn't forwarding to Tempo".
func Init(ctx context.Context, log *slog.Logger, serviceName, otlpEndpoint string) (shutdown func(context.Context) error) {
	if otlpEndpoint == "" {
		log.WarnContext(ctx, "otel tracing disabled: OTLP_ENDPOINT is not set")
		return func(context.Context) error { return nil }
	}

	exporter, err := otlptracegrpc.New(ctx, otlptracegrpc.WithEndpoint(otlpEndpoint), otlptracegrpc.WithInsecure())
	if err != nil {
		log.ErrorContext(ctx, "otel tracing disabled: failed to build OTLP exporter", "otlp_endpoint", otlpEndpoint, "error", err)
		return func(context.Context) error { return nil }
	}

	res, _ := resource.Merge(resource.Default(), resource.NewSchemaless(
		semconv.ServiceName(serviceName),
	))

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter, sdktrace.WithBatchTimeout(5*time.Second)),
		sdktrace.WithResource(res),
	)
	otel.SetTracerProvider(tp)

	log.InfoContext(ctx, "otel tracing enabled", "otlp_endpoint", otlpEndpoint)
	return tp.Shutdown
}
