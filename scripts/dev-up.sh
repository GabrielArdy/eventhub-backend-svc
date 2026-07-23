#!/bin/sh
# Brings up docker-compose.yml and runs migrations for every service
# (06-monorepo-structure.md §3.7). Generates a dev-only RS256 key pair on
# first run — never committed, never reused outside local dev.
set -e

cd "$(dirname "$0")/.."
ENV_FILE="deployments/docker/.env"

if [ ! -f "$ENV_FILE" ]; then
    echo "Generating dev-only RS256 key pair..."
    TMP_KEY=$(mktemp)
    TMP_PUB=$(mktemp)
    openssl genrsa -out "$TMP_KEY" 2048 >/dev/null 2>&1
    openssl rsa -in "$TMP_KEY" -pubout -out "$TMP_PUB" >/dev/null 2>&1
    PRIVATE_PEM=$(cat "$TMP_KEY")
    PUBLIC_PEM=$(cat "$TMP_PUB")
    rm -f "$TMP_KEY" "$TMP_PUB"
    {
        echo "JWT_PRIVATE_KEY_PEM=\"$PRIVATE_PEM\""
        echo "JWT_PUBLIC_KEY_PEM=\"$PUBLIC_PEM\""
    } > "$ENV_FILE"
fi

docker compose -f deployments/docker/docker-compose.yml --env-file "$ENV_FILE" up -d postgres redis nats

echo "Waiting for postgres..."
until docker compose -f deployments/docker/docker-compose.yml exec -T postgres pg_isready -U eventhub >/dev/null 2>&1; do
    sleep 1
done

./scripts/migrate.sh auth-service
./scripts/migrate.sh event-service
./scripts/migrate.sh ticketing-service
./scripts/migrate.sh payment-service
./scripts/migrate.sh attendance-service
./scripts/migrate.sh reporting-service
./scripts/migrate.sh notification-service

docker compose -f deployments/docker/docker-compose.yml --env-file "$ENV_FILE" up -d --build auth-service event-service ticketing-service payment-service attendance-service reporting-service notification-service gateway

echo "Dev infra is up. Gateway: http://localhost:8080/health"
