-- services/ticketing-service/migrations/0001_init.sql
-- +goose Up

CREATE TYPE order_status AS ENUM ('PENDING_PAYMENT', 'PAID', 'EXPIRED', 'CANCELLED', 'REFUNDED');

-- user_id/event_id/ticket_type_id are opaque foreign IDs from other
-- bounded contexts (auth-service, event-service) — stored as TEXT, never
-- dereferenced in-process or joined against (05-domain-driven-design.md
-- §3.3 "held as an opaque ID").
CREATE TABLE orders (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id           TEXT NOT NULL,
    event_id          TEXT NOT NULL,
    status            order_status NOT NULL DEFAULT 'PENDING_PAYMENT',
    expires_at        TIMESTAMPTZ NOT NULL,
    subtotal_idr      BIGINT NOT NULL,
    platform_fee_idr  BIGINT NOT NULL DEFAULT 0,
    gateway_fee_idr   BIGINT NOT NULL DEFAULT 0,
    total_idr         BIGINT NOT NULL,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_orders_user_id ON orders (user_id);
-- Backs the background expiry sweep (ExpireOrdersUseCase).
CREATE INDEX idx_orders_expirable ON orders (expires_at) WHERE status = 'PENDING_PAYMENT';

CREATE TABLE order_items (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id        UUID NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    ticket_type_id  TEXT NOT NULL,
    quantity        INTEGER NOT NULL,
    unit_price_idr  BIGINT NOT NULL,
    subtotal_idr    BIGINT NOT NULL
);

CREATE INDEX idx_order_items_order_id ON order_items (order_id);
-- Backs SumActiveQuantityByUserAndTicketType (FR-TKT-003 per-user quota check).
CREATE INDEX idx_order_items_ticket_type_id ON order_items (ticket_type_id);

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
DROP TABLE order_items;
DROP TABLE orders;
DROP TYPE order_status;
