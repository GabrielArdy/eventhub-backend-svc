-- name: InsertOrganizerApplication :one
INSERT INTO organizer_applications (user_id, organization_name, identity_document_url, status, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: UpdateOrganizerApplication :exec
UPDATE organizer_applications SET
    status = $2,
    rejection_reason = $3,
    updated_at = $4
WHERE id = $1;

-- name: GetOrganizerApplicationByID :one
SELECT * FROM organizer_applications WHERE id = $1;

-- name: GetPendingOrganizerApplicationByUserID :one
SELECT * FROM organizer_applications WHERE user_id = $1 AND status = 'PENDING';
