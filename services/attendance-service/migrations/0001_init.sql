-- services/attendance-service/migrations/0001_init.sql
-- +goose Up

CREATE TYPE validity_status AS ENUM ('VALID', 'USED', 'EXPIRED', 'REFUNDED');

-- ticket_validity is a local, eventually-consistent projection populated
-- exclusively from ticketing-service's TicketIssued event via the
-- Anti-Corruption Layer — NOT the source of truth for ticket existence
-- (05-domain-driven-design.md §3.5/§7). id is ticketing-service's
-- TicketID, held as an opaque foreign key, never joined against.
CREATE TABLE ticket_validity (
    id              UUID PRIMARY KEY,
    event_id        TEXT NOT NULL,
    ticket_type_id  TEXT NOT NULL,
    seat_id         TEXT,
    qr_token_hash   TEXT NOT NULL,
    status          validity_status NOT NULL DEFAULT 'VALID',
    checked_in_at   TIMESTAMPTZ,
    checked_in_by   TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_ticket_validity_event_id ON ticket_validity (event_id);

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
DROP TABLE ticket_validity;
DROP TYPE validity_status;
