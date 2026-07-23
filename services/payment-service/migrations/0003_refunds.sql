-- services/payment-service/migrations/0003_refunds.sql
-- +goose Up

CREATE TYPE refund_trigger AS ENUM ('USER_REQUEST', 'ORGANIZER_CANCELLATION');
CREATE TYPE refund_status AS ENUM ('COMPLETED', 'REJECTED');

-- Audit trail of every refund attempt, success or rejected — always
-- inserted (FR-PAY-005/006), same "always record the attempt" convention
-- as notification-service's notifications table.
CREATE TABLE refunds (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    payment_id    UUID NOT NULL REFERENCES payments(id),
    order_id      TEXT NOT NULL,
    user_id       TEXT NOT NULL,
    event_id      TEXT NOT NULL,
    amount_idr    BIGINT NOT NULL,
    trigger       refund_trigger NOT NULL,
    status        refund_status NOT NULL,
    reason        TEXT NOT NULL DEFAULT '',
    reject_reason TEXT NOT NULL DEFAULT '',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_refunds_payment_id ON refunds (payment_id);
CREATE INDEX idx_refunds_user_id ON refunds (user_id);

-- +goose Down
DROP TABLE refunds;
DROP TYPE refund_status;
DROP TYPE refund_trigger;
