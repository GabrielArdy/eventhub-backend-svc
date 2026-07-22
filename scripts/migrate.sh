#!/bin/sh
# Runs Goose migrations for a single service (06-monorepo-structure.md §3.7).
# Usage: scripts/migrate.sh <service-name> [up|down]
set -e

SERVICE="$1"
DIRECTION="${2:-up}"

if [ -z "$SERVICE" ]; then
    echo "usage: scripts/migrate.sh <service-name> [up|down]" >&2
    exit 1
fi

cd "$(dirname "$0")/.."

DB_NAME="eventhub_$(echo "$SERVICE" | sed 's/-service$//')"
DATABASE_URL="${DATABASE_URL:-postgres://eventhub:eventhub@localhost:5432/${DB_NAME}?sslmode=disable}"

goose -dir "services/${SERVICE}/migrations" postgres "$DATABASE_URL" "$DIRECTION"
