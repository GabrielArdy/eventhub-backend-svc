-- name: InsertTicket :exec
INSERT INTO tickets (id, order_id, user_id, ticket_type_id, seat_id, status, qr_token, seat_code, sequential_code, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11);

-- name: GetTicketByID :one
SELECT * FROM tickets WHERE id = $1;

-- name: ListTicketsByUserID :many
SELECT * FROM tickets WHERE user_id = $1 ORDER BY created_at DESC;

-- name: ListTicketsByUserIDAndStatus :many
SELECT * FROM tickets WHERE user_id = $1 AND status = $2 ORDER BY created_at DESC;

-- name: ListTicketsByOrderID :many
SELECT * FROM tickets WHERE order_id = $1;

-- name: MarkTicketsRefundedByOrderID :exec
UPDATE tickets SET status = 'REFUNDED', updated_at = $2 WHERE order_id = $1 AND status = 'ACTIVE';
