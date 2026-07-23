-- services/reporting-service/migrations/0002_refunds_and_payouts.sql
-- +goose Up

-- refund_total_idr (FR-RPT-001) is incremented by a RefundCompleted
-- consumer, same running-counter projection pattern as every other
-- column here. payout_status (FR-RPT-001) mirrors payment-service's
-- payout_status enum values as plain TEXT — populated by a
-- PayoutFinalized consumer rather than a live cross-service call at
-- report-read time, preserving this service's read-side isolation
-- principle (16-reporting-module.md §6).
ALTER TABLE event_stats ADD COLUMN refund_total_idr BIGINT NOT NULL DEFAULT 0;
ALTER TABLE event_stats ADD COLUMN payout_status TEXT NOT NULL DEFAULT 'PENDING';

-- +goose Down
ALTER TABLE event_stats DROP COLUMN payout_status;
ALTER TABLE event_stats DROP COLUMN refund_total_idr;
