-- name: GetPayoutByEventID :one
SELECT * FROM payouts WHERE event_id = $1;

-- name: ListPayoutsByOrgID :many
SELECT * FROM payouts WHERE org_id = $1 ORDER BY scheduled_at DESC LIMIT $2 OFFSET $3;

-- name: CountPayoutsByOrgID :one
SELECT count(*) FROM payouts WHERE org_id = $1;

-- name: ListEventIDsPendingPayout :many
-- Distinct events with at least one still-PAID payment and no
-- terminal/held payout row yet — candidates for the D+7 sweep
-- (payout_sweep.go) to check against event-service's EndAt. A PENDING
-- row (left behind by a since-released ON_HOLD) doesn't block
-- reconsideration — only PAID/FORFEITED/ON_HOLD do.
SELECT DISTINCT p.event_id FROM payments p
WHERE p.status = 'PAID'
  AND NOT EXISTS (
    SELECT 1 FROM payouts po
    WHERE po.event_id = p.event_id AND po.status IN ('PAID', 'FORFEITED', 'ON_HOLD')
  )
LIMIT $1;

-- name: UpsertPayoutPaid :exec
-- Finalizes a payout as PAID (FR-PAY-007) — an upsert rather than a
-- plain insert since a PENDING row may already exist (left behind by a
-- since-released ON_HOLD). The guard is the same race backstop
-- MarkPayoutForfeited uses: whichever of the sweep or a concurrent
-- hold/forfeit commits first wins.
INSERT INTO payouts (event_id, org_id, amount_idr, status, scheduled_at, paid_at, created_at, updated_at)
VALUES ($1, $2, $3, 'PAID', $4, $5, $6, $7)
ON CONFLICT (event_id) DO UPDATE SET
    amount_idr = EXCLUDED.amount_idr,
    status = 'PAID',
    scheduled_at = EXCLUDED.scheduled_at,
    paid_at = EXCLUDED.paid_at,
    updated_at = EXCLUDED.updated_at
WHERE payouts.status NOT IN ('PAID', 'FORFEITED', 'ON_HOLD');

-- name: MarkPayoutForfeited :exec
-- ON CONFLICT is the race backstop against payout_sweep.go finalizing a
-- PAID row for the same event concurrently; "status != 'PAID'" means
-- whichever commits first wins, the loser's write is a no-op rather than
-- an error. Forfeiture overrides ON_HOLD too — event cancellation is more
-- final than a dispute hold.
INSERT INTO payouts (event_id, org_id, amount_idr, status, scheduled_at, updated_at)
VALUES ($1, $2, 0, 'FORFEITED', now(), now())
ON CONFLICT (event_id) DO UPDATE SET status = 'FORFEITED', updated_at = now()
WHERE payouts.status != 'PAID';

-- name: HoldPayout :exec
-- FR-ADM-003 — Admin places a payout ON_HOLD pending dispute
-- investigation (BR-PAY-007). Upsert: most events won't have a payout
-- row yet at hold-time (the sweep only creates one once eligible), so
-- this creates a placeholder ON_HOLD row directly rather than requiring
-- one to already exist. Cannot hold an already-PAID or FORFEITED payout
-- — those are terminal.
INSERT INTO payouts (event_id, org_id, amount_idr, status, scheduled_at, updated_at)
VALUES ($1, $2, 0, 'ON_HOLD', $3, now())
ON CONFLICT (event_id) DO UPDATE SET status = 'ON_HOLD', updated_at = now()
WHERE payouts.status NOT IN ('PAID', 'FORFEITED');

-- name: ReleasePayout :exec
-- FR-ADM-003 — Admin releases a payout back to PENDING once a dispute
-- resolves, making it eligible for the next sweep pass again.
UPDATE payouts SET status = 'PENDING', updated_at = now()
WHERE event_id = $1 AND status = 'ON_HOLD';
