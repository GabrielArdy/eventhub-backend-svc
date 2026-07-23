-- services/payment-service/migrations/0004_payouts.sql
-- +goose Up

CREATE TYPE payout_status AS ENUM ('PENDING', 'PAID', 'FORFEITED');

-- One row per event (FR-PAY-007, FR-ADM-003) — the D+7 sweep
-- (payout_sweep.go) creates it directly as PAID, or BulkRefundUseCase
-- marks it FORFEITED on event cancellation (FR-ORG-008). UNIQUE(event_id)
-- is the race backstop between those two paths racing each other.
CREATE TABLE payouts (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id     TEXT NOT NULL UNIQUE,
    org_id       TEXT NOT NULL,
    amount_idr   BIGINT NOT NULL DEFAULT 0,
    status       payout_status NOT NULL DEFAULT 'PENDING',
    scheduled_at TIMESTAMPTZ NOT NULL,
    paid_at      TIMESTAMPTZ,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_payouts_org_id ON payouts (org_id);

-- +goose Down
DROP TABLE payouts;
DROP TYPE payout_status;
