// Package telemetry sets up OpenTelemetry tracing for a service with a
// one-line Init(serviceName) call (06-monorepo-structure.md §3.4,
// 12-observability.md — Distributed Tracing Strategy).
package telemetry

import (
	"context"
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
func Init(ctx context.Context, serviceName, otlpEndpoint string) (shutdown func(context.Context) error) {
	if otlpEndpoint == "" {
		return func(context.Context) error { return nil }
	}

	exporter, err := otlptracegrpc.New(ctx, otlptracegrpc.WithEndpoint(otlpEndpoint), otlptracegrpc.WithInsecure())
	if err != nil {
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

	return tp.Shutdown
}
