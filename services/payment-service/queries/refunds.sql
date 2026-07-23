-- name: InsertRefund :one
INSERT INTO refunds (payment_id, order_id, user_id, event_id, amount_idr, trigger, status, reason, reject_reason, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
RETURNING id;
