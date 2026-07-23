-- name: InsertNotification :exec
INSERT INTO notifications (user_id, channel, type, recipient, subject, body, status, error, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9);
