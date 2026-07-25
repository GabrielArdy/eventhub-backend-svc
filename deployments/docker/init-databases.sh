#!/bin/sh
# Creates one logical database per service on the shared local Postgres
# instance (10-database-design.md §1). Runs once, on first container init.
set -e

for db in eventhub_event eventhub_ticketing eventhub_payment eventhub_attendance eventhub_notification eventhub_reporting eventhub_admin eventhub_media; do
    psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" <<-EOSQL
        CREATE DATABASE $db;
EOSQL
done
