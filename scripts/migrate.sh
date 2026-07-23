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
DATABASE_URL="$(DB_URL)$DB_NAME?sslmode=disable"

# goose tracks applied migrations in one version table per *database*, not
# per migration directory. When every service shares a single Postgres
# database (e.g. Railway's one-plugin-instance setup) instead of one
# logical DB each, every service's migrations would otherwise collide on
# the shared default table (goose_db_version) — whichever service
# migrates first "claims" version 1, and every other service's own
# version-1 migration then gets silently skipped as already-applied even
# though its tables were never created. A per-service table name isolates
# each service's migration history within the shared database.
VERSION_TABLE="goose_db_version_$(echo "$SERVICE" | sed 's/-service$//')"

goose -dir "services/${SERVICE}/migrations" -table "$VERSION_TABLE" postgres "$DATABASE_URL" "$DIRECTION"
