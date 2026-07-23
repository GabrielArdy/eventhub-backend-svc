-- services/event-service/migrations/0001_init.sql
-- +goose Up

CREATE TYPE event_status AS ENUM ('DRAFT', 'PUBLISHED', 'ONGOING', 'COMPLETED', 'CANCELLED', 'POSTPONED');
CREATE TYPE venue_type AS ENUM ('OFFLINE', 'ONLINE');
CREATE TYPE layout_type AS ENUM ('ZONE', 'SEAT_MAP');

CREATE TABLE events (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id           TEXT NOT NULL,
    title            TEXT NOT NULL,
    description      TEXT NOT NULL DEFAULT '',
    category         TEXT NOT NULL DEFAULT '',
    start_at         TIMESTAMPTZ NOT NULL,
    end_at           TIMESTAMPTZ NOT NULL,
    venue_type       venue_type NOT NULL,
    venue_address    TEXT NOT NULL DEFAULT '',
    venue_online_url TEXT NOT NULL DEFAULT '',
    max_capacity     INTEGER NOT NULL,
    status           event_status NOT NULL DEFAULT 'DRAFT',
    cancel_reason    TEXT NOT NULL DEFAULT '',
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT chk_events_schedule CHECK (end_at > start_at)
);

CREATE INDEX idx_events_org_id ON events (org_id);
CREATE INDEX idx_events_status ON events (status);

CREATE TABLE ticket_types (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id        UUID NOT NULL REFERENCES events(id) ON DELETE CASCADE,
    name            TEXT NOT NULL,
    price_idr       BIGINT NOT NULL,
    quota           INTEGER NOT NULL,
    quota_sold      INTEGER NOT NULL DEFAULT 0,
    sale_start_at   TIMESTAMPTZ NOT NULL,
    sale_end_at     TIMESTAMPTZ NOT NULL,
    max_per_user    INTEGER NOT NULL,
    active          BOOLEAN NOT NULL DEFAULT true,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT chk_ticket_types_quota CHECK (quota_sold <= quota)
);

CREATE INDEX idx_ticket_types_event_id ON ticket_types (event_id);

-- One layout per event (05-domain-driven-design.md §3.2 — Either Zone[] or
-- Seat[], never both — enforced by storing exactly one typed row).
CREATE TABLE event_layouts (
    event_id    UUID PRIMARY KEY REFERENCES events(id) ON DELETE CASCADE,
    type        layout_type NOT NULL,
    data        JSONB NOT NULL,
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE outbox_events (
    id            BIGSERIAL PRIMARY KEY,
    event_type    TEXT NOT NULL,
    payload       JSONB NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    dispatched_at TIMESTAMPTZ
);

CREATE INDEX idx_outbox_events_undispatched ON outbox_events (id) WHERE dispatched_at IS NULL;

-- +goose Down
DROP TABLE outbox_events;
DROP TABLE event_layouts;
DROP TABLE ticket_types;
DROP TABLE events;
DROP TYPE layout_type;
DROP TYPE venue_type;
DROP TYPE event_status;
