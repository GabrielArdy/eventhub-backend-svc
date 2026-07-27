-- name: InsertPayment :one
INSERT INTO payments (order_id, event_id, user_id, method, status, idempotency_key, subtotal_idr, platform_fee_idr, gateway_fee_idr, total_idr, va_number, bank_code, redirect_url, channel, expires_at, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17)
RETURNING *;

-- name: UpdatePaymentStatus :exec
UPDATE payments SET status = $2, updated_at = $3 WHERE id = $1;

-- name: GetPaymentByID :one
SELECT * FROM payments WHERE id = $1;

-- name: GetPaymentByOrderID :one
SELECT * FROM payments WHERE order_id = $1;

-- name: GetPaymentByIdempotencyKey :one
SELECT * FROM payments WHERE idempotency_key = $1;

-- name: ListExpirablePayments :many
SELECT * FROM payments
WHERE status = 'WAITING_PAYMENT' AND expires_at <= sqlc.arg(expires_at)
ORDER BY expires_at
LIMIT sqlc.arg(row_limit)::int;

-- name: ListPaidPaymentsByEventID :many
SELECT * FROM payments WHERE event_id = $1 AND status = 'PAID';

-- name: SumNetAmountByEventID :one
-- Feeds the D+7 payout sweep (payout_sweep.go) — summing only still-PAID
-- payments nets out refunds for free, since MarkRefunded already
-- transitions a refunded payment out of PAID.
SELECT COALESCE(SUM(total_idr), 0)::bigint FROM payments WHERE event_id = $1 AND status = 'PAID';
