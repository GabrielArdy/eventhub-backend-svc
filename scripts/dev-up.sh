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
    openssl genrsa -out "$TMP_KEY" 2048 >/dev/null 2>&1
    PEM=$(cat "$TMP_KEY")
    rm -f "$TMP_KEY"
    {
        echo "JWT_PRIVATE_KEY_PEM=\"$PEM\""
    } > "$ENV_FILE"
fi

docker compose -f deployments/docker/docker-compose.yml --env-file "$ENV_FILE" up -d postgres redis nats

echo "Waiting for postgres..."
until docker compose -f deployments/docker/docker-compose.yml exec -T postgres pg_isready -U eventhub >/dev/null 2>&1; do
    sleep 1
done

./scripts/migrate.sh auth-service

echo "Dev infra is up. Run 'go run ./services/auth-service/cmd' with DATABASE_URL/REDIS_URL/JWT_PRIVATE_KEY_PEM set to start auth-service locally."
