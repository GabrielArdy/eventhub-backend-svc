#!/bin/sh
# Truncates a service's seeded/dev data (counterpart to scripts/seed.sh) so
# a re-seed starts from empty tables instead of upserting over stale rows.
# Only auth-service and event-service have seed data — same scope as
# seed.sh. outbox_events is included since both services have one.
# Usage: scripts/truncate.sh <service-name>
set -e

SERVICE="$1"

if [ -z "$SERVICE" ]; then
    echo "usage: scripts/truncate.sh <service-name>" >&2
    exit 1
fi

cd "$(dirname "$0")/.."

DB_NAME="eventhub_$(echo "$SERVICE" | sed 's/-service$//')"
DB_URL_PREFIX="http://localhost:5432/${DB_NAME}"
DATABASE_URL="${DB_URL_PREFIX}?sslmode=disable"

case "$SERVICE" in
    auth-service)
        TABLES="organizer_applications, outbox_events, users"
        ;;
    event-service)
        TABLES="ticket_types, event_layouts, events, outbox_events"
        ;;
    *)
        echo "no seed data defined for '$SERVICE' yet"
        exit 0
        ;;
esac

echo "truncating [$TABLES] on $DB_NAME ..."
psql "$DATABASE_URL" -c "TRUNCATE TABLE $TABLES RESTART IDENTITY CASCADE;"
echo "done."
