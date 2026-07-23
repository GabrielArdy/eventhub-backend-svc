-- services/ticketing-service/migrations/0004_tickets.sql
-- +goose Up

CREATE TYPE ticket_status AS ENUM ('ACTIVE', 'USED', 'EXPIRED', 'REFUNDED');

-- Ticket is created only by ConfirmOrderPaidUseCase, immediately after
-- payment settlement — id is caller-supplied (see orders.id's identical
-- convention in 0001_init.sql) so the QR token can be signed over the
-- ticket_id before this row is inserted (12-ticketing-module.md §7).
CREATE TABLE tickets (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id        UUID NOT NULL REFERENCES orders(id) ON DELETE RESTRICT,
    user_id         TEXT NOT NULL,
    ticket_type_id  TEXT NOT NULL,
    seat_id         UUID REFERENCES seats(id),
    status          ticket_status NOT NULL DEFAULT 'ACTIVE',
    qr_token        TEXT NOT NULL,
    checkin_at      TIMESTAMPTZ,
    checkin_by      TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT uq_tickets_qr_token UNIQUE (qr_token)
);

CREATE INDEX idx_tickets_user_id ON tickets (user_id);
CREATE INDEX idx_tickets_order_id ON tickets (order_id);

-- +goose Down
DROP TABLE tickets;
DROP TYPE ticket_status;
