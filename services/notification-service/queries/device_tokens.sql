-- name: UpsertDeviceToken :exec
INSERT INTO device_tokens (user_id, token, platform, updated_at)
VALUES ($1, $2, $3, now())
ON CONFLICT (user_id, token) DO UPDATE SET platform = $3, updated_at = now();

-- name: ListDeviceTokensByUserID :many
SELECT * FROM device_tokens WHERE user_id = $1;
