-- name: InsertPayout :one
INSERT INTO payouts (event_id, org_id, amount_idr, status, scheduled_at, paid_at, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: GetPayoutByEventID :one
SELECT * FROM payouts WHERE event_id = $1;

-- name: ListPayoutsByOrgID :many
SELECT * FROM payouts WHERE org_id = $1 ORDER BY scheduled_at DESC LIMIT $2 OFFSET $3;

-- name: CountPayoutsByOrgID :one
SELECT count(*) FROM payouts WHERE org_id = $1;

-- name: ListEventIDsPendingPayout :many
-- Distinct events with at least one still-PAID payment and no payout row
-- yet — candidates for the D+7 sweep (payout_sweep.go) to check against
-- event-service's EndAt.
SELECT DISTINCT p.event_id FROM payments p
WHERE p.status = 'PAID'
  AND NOT EXISTS (SELECT 1 FROM payouts po WHERE po.event_id = p.event_id)
LIMIT $1;

-- name: MarkPayoutForfeited :exec
-- ON CONFLICT is the race backstop against payout_sweep.go inserting a
-- PAID row for the same event concurrently; "status != 'PAID'" on both
-- paths means whichever commits first wins, the loser's write is a no-op
-- rather than an error.
INSERT INTO payouts (event_id, org_id, amount_idr, status, scheduled_at, updated_at)
VALUES ($1, $2, 0, 'FORFEITED', now(), now())
ON CONFLICT (event_id) DO UPDATE SET status = 'FORFEITED', updated_at = now()
WHERE payouts.status != 'PAID';
