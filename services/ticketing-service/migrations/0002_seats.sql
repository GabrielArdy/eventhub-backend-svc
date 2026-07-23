-- services/ticketing-service/migrations/0002_seats.sql
-- +goose Up

CREATE TYPE seat_status AS ENUM ('AVAILABLE', 'LOCKED', 'SOLD', 'UNAVAILABLE');

-- Seat is a separate aggregate from Order, materialized here from
-- event-service's EventLayout.data JSON on first access — Seat needs its
-- own durable row (in this service's DB) for `FOR UPDATE SKIP LOCKED` to
-- contend over, which a cross-service JSON blob cannot provide
-- (05-domain-driven-design.md §3.3).
CREATE TABLE seats (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id           TEXT NOT NULL,
    row_label          TEXT NOT NULL,
    seat_number        TEXT NOT NULL,
    status             seat_status NOT NULL DEFAULT 'AVAILABLE',
    locked_by_order_id TEXT,
    locked_until       TIMESTAMPTZ,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT uq_seats_event_row_number UNIQUE (event_id, row_label, seat_number)
);

CREATE INDEX idx_seats_event_id ON seats (event_id);

-- +goose Down
DROP TABLE seats;
DROP TYPE seat_status;
