#!/bin/sh
# Seeds synthetic dev data for a service via its cmd/seed
# (06-monorepo-structure.md §3.7). Only auth-service (users, every Role)
# and event-service (events + ticket types) have seed data — order/payment
# data (ticketing-service, payment-service) is intentionally never seeded.
# Usage: scripts/seed.sh <service-name>
set -e

SERVICE="$1"

if [ -z "$SERVICE" ]; then
    echo "usage: scripts/seed.sh <service-name>" >&2
    exit 1
fi

cd "$(dirname "$0")/.."

DB_NAME="eventhub_$(echo "$SERVICE" | sed 's/-service$//')"
DB_URL_PREFIX="postgresql://postgres:postgres@localhost:5432/"
DATABASE_URL="${DB_URL_PREFIX}${DB_NAME}?sslmode=disable"

case "$SERVICE" in
    auth-service|event-service)
        DATABASE_URL="$DATABASE_URL" go run "./services/${SERVICE}/cmd/seed"
        ;;
    *)
        echo "no seed data defined for '$SERVICE' yet"
        ;;
esac
