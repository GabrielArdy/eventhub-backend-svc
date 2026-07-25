-- name: InsertMediaAsset :one
INSERT INTO media_assets (uploader_user_id, purpose, object_key, thumb_object_key, content_type, size_bytes, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: GetMediaAssetByID :one
SELECT * FROM media_assets WHERE id = $1;
