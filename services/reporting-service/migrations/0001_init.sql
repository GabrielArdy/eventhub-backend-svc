-- services/reporting-service/migrations/0001_init.sql
-- +goose Up

-- event_id/org_id/ticket_type_id are opaque foreign IDs from other
-- bounded contexts — stored as TEXT, never dereferenced in-process
-- (05-domain-driven-design.md §3.3 "held as an opaque ID"). This table
-- (and the two below) are local projections, not the source of truth for
-- anything they summarize (16-reporting-module.md §12).
CREATE TABLE event_stats (
    event_id       TEXT PRIMARY KEY,
    org_id         TEXT NOT NULL,
    ticket_sold    INTEGER NOT NULL DEFAULT 0,
    revenue_gross_idr BIGINT NOT NULL DEFAULT 0,
    platform_fee_idr  BIGINT NOT NULL DEFAULT 0,
    gateway_fee_idr   BIGINT NOT NULL DEFAULT 0,
    revenue_net_idr   BIGINT NOT NULL DEFAULT 0,
    checkin_count  INTEGER NOT NULL DEFAULT 0,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_event_stats_org_id ON event_stats (org_id);

CREATE TABLE ticket_type_sales (
    event_id       TEXT NOT NULL REFERENCES event_stats(event_id) ON DELETE CASCADE,
    ticket_type_id TEXT NOT NULL,
    count          INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (event_id, ticket_type_id)
);

CREATE TABLE daily_sales (
    event_id    TEXT NOT NULL REFERENCES event_stats(event_id) ON DELETE CASCADE,
    sale_date   DATE NOT NULL,
    count       INTEGER NOT NULL DEFAULT 0,
    revenue_idr BIGINT NOT NULL DEFAULT 0,
    PRIMARY KEY (event_id, sale_date)
);

-- +goose Down
DROP TABLE daily_sales;
DROP TABLE ticket_type_sales;
DROP TABLE event_stats;
