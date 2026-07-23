-- name: InsertOrder :one
INSERT INTO orders (user_id, event_id, status, expires_at, subtotal_idr, platform_fee_idr, gateway_fee_idr, total_idr, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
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
