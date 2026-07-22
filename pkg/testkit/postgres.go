// Package testkit provides Testcontainers helpers (Postgres, Redis, NATS)
// for integration tests (06-monorepo-structure.md §3.4,
// 18-testing-architecture.md). Any test touching the seat-lock or
// payment-webhook path runs against real containers, never mocks
// (19-testing-strategy.md §6).
package testkit

import (
	"context"
	"fmt"
	"testing"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

// StartPostgres launches a disposable PostgreSQL 16 container and returns
// its connection string. The container is terminated automatically via
// t.Cleanup — callers never manage lifecycle themselves.
func StartPostgres(t *testing.T, dbName string) string {
	t.Helper()
	ctx := context.Background()

	req := testcontainers.ContainerRequest{
		Image:        "postgres:16-alpine",
		ExposedPorts: []string{"5432/tcp"},
		Env: map[string]string{
			"POSTGRES_USER":     "eventhub",
			"POSTGRES_PASSWORD": "eventhub",
			"POSTGRES_DB":       dbName,
		},
		WaitingFor: wait.ForListeningPort("5432/tcp"),
	}
	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	if err != nil {
		t.Fatalf("testkit: start postgres container: %v", err)
	}
	t.Cleanup(func() { _ = container.Terminate(context.Background()) })

	host, err := container.Host(ctx)
	if err != nil {
		t.Fatalf("testkit: postgres host: %v", err)
	}
	port, err := container.MappedPort(ctx, "5432")
	if err != nil {
		t.Fatalf("testkit: postgres port: %v", err)
	}
	return fmt.Sprintf("postgres://eventhub:eventhub@%s:%s/%s?sslmode=disable", host, port.Port(), dbName)
}

// StartRedis launches a disposable Redis 7 container and returns its address.
func StartRedis(t *testing.T) string {
	t.Helper()
	ctx := context.Background()

	req := testcontainers.ContainerRequest{
		Image:        "redis:7-alpine",
		ExposedPorts: []string{"6379/tcp"},
		WaitingFor:   wait.ForListeningPort("6379/tcp"),
	}
	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	if err != nil {
		t.Fatalf("testkit: start redis container: %v", err)
	}
	t.Cleanup(func() { _ = container.Terminate(context.Background()) })

	host, err := container.Host(ctx)
	if err != nil {
		t.Fatalf("testkit: redis host: %v", err)
	}
	port, err := container.MappedPort(ctx, "6379")
	if err != nil {
		t.Fatalf("testkit: redis port: %v", err)
	}
	return fmt.Sprintf("%s:%s", host, port.Port())
}
