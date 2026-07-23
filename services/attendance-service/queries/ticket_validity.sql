-- name: InsertTicketValidity :exec
INSERT INTO ticket_validity (id, event_id, ticket_type_id, seat_id, qr_token_hash, status, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
ON CONFLICT (id) DO NOTHING;

-- name: GetTicketValidityByID :one
SELECT * FROM ticket_validity WHERE id = $1;

-- name: SelectTicketValidityForUpdate :one
SELECT * FROM ticket_validity WHERE id = $1 FOR UPDATE;

-- name: CheckInTicketValidity :execrows
UPDATE ticket_validity
SET status = 'USED', checked_in_at = $2, checked_in_by = $3, updated_at = $2
WHERE id = $1 AND status = 'VALID'; -- guarded transition, defense-in-depth beyond the row lock itself
