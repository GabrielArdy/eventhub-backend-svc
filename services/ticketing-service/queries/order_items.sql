-- name: InsertOrderItem :exec
INSERT INTO order_items (order_id, ticket_type_id, quantity, unit_price_idr, subtotal_idr, seat_id, ticket_type_code)
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: ListOrderItemsByOrderID :many
SELECT * FROM order_items WHERE order_id = $1;

-- name: SumActiveQuantityByUserAndTicketType :one
SELECT COALESCE(SUM(oi.quantity), 0)::bigint FROM order_items oi
JOIN orders o ON o.id = oi.order_id
WHERE o.user_id = sqlc.arg(user_id)
  AND oi.ticket_type_id = sqlc.arg(ticket_type_id)
  AND o.status IN ('PENDING_PAYMENT', 'PAID');
