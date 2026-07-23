-- services/payment-service/migrations/0002_event_id.sql
-- +goose Up

-- Fetched from ticketing-service's OrderInfo at initiation — needed by
-- reporting-service to attribute revenue to an event without a
-- synchronous call back into payment-service (FR-RPT-001).
ALTER TABLE payments ADD COLUMN event_id TEXT NOT NULL DEFAULT '';
CREATE INDEX idx_payments_event_id ON payments (event_id);

-- +goose Down
DROP INDEX IF EXISTS idx_payments_event_id;
ALTER TABLE payments DROP COLUMN event_id;
