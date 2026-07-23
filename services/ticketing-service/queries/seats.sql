-- name: EnsureSeat :exec
INSERT INTO seats (event_id, row_label, seat_number)
VALUES ($1, $2, $3)
ON CONFLICT (event_id, row_label, seat_number) DO NOTHING;

-- name: ListSeatsByEventID :many
SELECT * FROM seats WHERE event_id = $1 ORDER BY row_label, seat_number;

-- name: ListSeatsByIDs :many
SELECT * FROM seats WHERE id = ANY(sqlc.arg(ids)::uuid[]);

-- sqlc query: services/ticketing-service/queries/seats.sql
-- name: SelectSeatForUpdate :one
SELECT * FROM seats
WHERE id = $1 AND status = 'AVAILABLE'
FOR UPDATE SKIP LOCKED;

-- name: LockSeat :execrows
UPDATE seats
SET status = 'LOCKED', locked_by_order_id = $2, locked_until = $3, updated_at = now()
WHERE id = $1 AND status = 'AVAILABLE'; -- guarded transition, defense-in-depth beyond the lock itself

-- name: ReleaseSeat :exec
UPDATE seats
SET status = 'AVAILABLE', locked_by_order_id = NULL, locked_until = NULL, updated_at = now()
WHERE id = $1;

-- name: MarkSeatSold :exec
UPDATE seats SET status = 'SOLD', updated_at = now() WHERE id = $1;
