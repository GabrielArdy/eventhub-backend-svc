-- services/payment-service/migrations/0005_payout_hold.sql
-- +goose Up

-- FR-ADM-003/BR-PAY-007: Admin can place an event's payout ON_HOLD
-- pending dispute investigation and release it once resolved. Adding a
-- bare enum value to an existing type is safe inside a transaction on
-- Postgres 12+ as long as the new value isn't referenced in the same
-- transaction — it isn't here.
ALTER TYPE payout_status ADD VALUE 'ON_HOLD';

-- +goose Down
-- Postgres has no ALTER TYPE ... DROP VALUE. Reverting this requires
-- recreating the enum type and remapping every row currently ON_HOLD —
-- intentionally not automated here; not expected to ever run in practice.
SELECT 1;
