-- name: InsertOutboxEvent :exec
INSERT INTO outbox_events (event_type, payload) VALUES ($1, $2);

-- name: FetchUndispatchedOutboxEvents :many
SELECT id, event_type, payload, created_at FROM outbox_events
WHERE dispatched_at IS NULL
ORDER BY id
LIMIT $1;

-- name: MarkOutboxEventDispatched :exec
UPDATE outbox_events SET dispatched_at = now() WHERE id = $1;
