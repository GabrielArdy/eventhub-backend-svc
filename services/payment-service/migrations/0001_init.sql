-- services/payment-service/migrations/0001_init.sql
-- +goose Up

CREATE TYPE payment_status AS ENUM ('WAITING_PAYMENT', 'PAID', 'FAILED', 'EXPIRED', 'REFUNDED');
CREATE TYPE payment_method AS ENUM ('BANK_TRANSFER', 'EWALLET', 'CREDIT_CARD');

-- order_id/user_id are opaque foreign IDs from ticketing-service/
-- auth-service — stored as TEXT, never dereferenced in-process
-- (05-domain-driven-design.md §3.3 "held as an opaque ID"). The unique
-- constraints below are the real correctness guarantees for
-- PAYMENT_EXISTS and BR-PAY-006's webhook dedup — Redis, if added later,
-- would only be a fast-path optimization on top of these
-- (10-database-design.md §7.4).
CREATE TABLE payments (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id          TEXT NOT NULL,
    user_id           TEXT NOT NULL,
    method            payment_method NOT NULL,
    status            payment_status NOT NULL DEFAULT 'WAITING_PAYMENT',
    idempotency_key   TEXT NOT NULL,
    subtotal_idr      BIGINT NOT NULL,
    platform_fee_idr  BIGINT NOT NULL,
    gateway_fee_idr   BIGINT NOT NULL,
    total_idr         BIGINT NOT NULL,
    va_number         TEXT NOT NULL DEFAULT '',
    bank_code         TEXT NOT NULL DEFAULT '',
    redirect_url      TEXT NOT NULL DEFAULT '',
    expires_at        TIMESTAMPTZ NOT NULL,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT uq_payments_order_id UNIQUE (order_id),
    CONSTRAINT uq_payments_idempotency_key UNIQUE (idempotency_key)
);

CREATE INDEX idx_payments_user_id ON payments (user_id);
CREATE INDEX idx_payments_expirable ON payments (expires_at) WHERE status = 'WAITING_PAYMENT';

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
DROP TABLE payments;
DROP TYPE payment_method;
DROP TYPE payment_status;
