-- name: UpsertEventLayout :exec
INSERT INTO event_layouts (event_id, type, data, status, updated_at)
VALUES ($1, $2, $3, $4, now())
ON CONFLICT (event_id) DO UPDATE SET type = $2, data = $3, status = $4, updated_at = now();

-- name: GetEventLayoutByEventID :one
SELECT * FROM event_layouts WHERE event_id = $1;
