-- name: InsertTicketType :one
INSERT INTO ticket_types (event_id, name, code, price_idr, quota, sale_start_at, sale_end_at, max_per_user, active, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
RETURNING *;

-- name: UpdateTicketType :exec
UPDATE ticket_types SET
    name = $3,
    code = $4,
    price_idr = $5,
    quota = $6,
    sale_start_at = $7,
    sale_end_at = $8,
    max_per_user = $9,
    active = $10,
    updated_at = $11
WHERE id = $1 AND event_id = $2;

-- name: ListTicketTypesByEventID :many
SELECT * FROM ticket_types WHERE event_id = $1 ORDER BY created_at;

-- name: GetTicketTypeByID :one
SELECT * FROM ticket_types WHERE id = $1 AND event_id = $2;

-- name: ReserveTicketTypeQuota :one
UPDATE ticket_types
SET quota_sold = quota_sold + sqlc.arg(qty), updated_at = now()
WHERE id = sqlc.arg(id) AND quota_sold + sqlc.arg(qty) <= quota
RETURNING quota_sold;

-- name: ReleaseTicketTypeQuota :exec
UPDATE ticket_types
SET quota_sold = quota_sold - sqlc.arg(qty), updated_at = now()
WHERE id = sqlc.arg(id);

-- name: DeactivateExpiredTicketTypes :execrows
-- FR-TKT-006's proactive sale-window close-out sweep — a single
-- set-based UPDATE, no aggregate load/loop needed (matches
-- ReserveTicketTypeQuota's existing precedent of a direct UPDATE
-- bypassing the full Event.Save()). CreateOrderUseCase's reactive check
-- already blocks purchases correctly; this only keeps the active flag's
-- visibility (browse/organizer views) fresh without waiting for a
-- purchase attempt to reveal it.
UPDATE ticket_types SET active = false, updated_at = now()
WHERE active = true AND sale_end_at < now();
