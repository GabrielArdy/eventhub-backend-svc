-- name: InsertEvent :one
INSERT INTO events (org_id, title, description, category, start_at, end_at, venue_type, venue_address, venue_online_url, max_capacity, status, fee_bearer, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
RETURNING *;

-- name: UpdateEvent :exec
UPDATE events SET
    title = $2,
    description = $3,
    category = $4,
    start_at = $5,
    end_at = $6,
    venue_type = $7,
    venue_address = $8,
    venue_online_url = $9,
    max_capacity = $10,
    status = $11,
    cancel_reason = $12,
    updated_at = $13
WHERE id = $1;

-- name: GetEventByID :one
SELECT * FROM events WHERE id = $1;

-- name: ListEventsByOrgID :many
SELECT * FROM events WHERE org_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3;

-- name: CountEventsByOrgID :one
SELECT count(*) FROM events WHERE org_id = $1;

-- name: UpdateEventFeeBearer :exec
-- Standalone setter (FR-ORG-012) — not subject to UpdateEvent's 6h
-- edit-lock window, since fee-bearer configuration isn't a schedule/venue
-- edit.
UPDATE events SET fee_bearer = $2, updated_at = $3 WHERE id = $1;

-- name: ListPublishedEvents :many
-- FR-TKT-001 — the one read path in this service intentionally not
-- org-scoped: a public browse/search over every PUBLISHED event.
SELECT * FROM events
WHERE status = 'PUBLISHED'
  AND (sqlc.narg(category)::text IS NULL OR category = sqlc.narg(category))
  AND (sqlc.narg(from_at)::timestamptz IS NULL OR start_at >= sqlc.narg(from_at))
  AND (sqlc.narg(to_at)::timestamptz IS NULL OR start_at <= sqlc.narg(to_at))
ORDER BY start_at ASC
LIMIT $1 OFFSET $2;

-- name: CountPublishedEvents :one
SELECT count(*) FROM events
WHERE status = 'PUBLISHED'
  AND (sqlc.narg(category)::text IS NULL OR category = sqlc.narg(category))
  AND (sqlc.narg(from_at)::timestamptz IS NULL OR start_at >= sqlc.narg(from_at))
  AND (sqlc.narg(to_at)::timestamptz IS NULL OR start_at <= sqlc.narg(to_at));
