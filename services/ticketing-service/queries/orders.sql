-- name: InsertOrder :one
-- id is caller-supplied (not DB-generated) so SEAT_MAP orders can lock
-- seats under the order's own ID before this row exists
-- (13-seat-reservation-module.md §5.2).
INSERT INTO orders (id, user_id, event_id, status, expires_at, subtotal_idr, platform_fee_idr, gateway_fee_idr, total_idr, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
RETURNING *;

-- name: UpdateOrder :exec
UPDATE orders SET status = $2, updated_at = $3 WHERE id = $1;

-- name: GetOrderByID :one
SELECT * FROM orders WHERE id = $1;

-- name: ListExpirableOrders :many
SELECT * FROM orders
WHERE status = 'PENDING_PAYMENT' AND expires_at <= sqlc.arg(expires_at)
ORDER BY expires_at
LIMIT sqlc.arg(row_limit)::int;
