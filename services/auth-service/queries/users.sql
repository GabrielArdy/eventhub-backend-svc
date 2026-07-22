-- name: InsertUser :one
INSERT INTO users (full_name, email, password_hash, role, status, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: UpdateUser :exec
UPDATE users SET
    full_name = $2,
    avatar_url = $3,
    password_hash = $4,
    role = $5,
    status = $6,
    org_id = $7,
    failed_login_attempts = $8,
    last_failed_login_at = $9,
    locked_until = $10,
    updated_at = $11
WHERE id = $1;

-- name: GetUserByID :one
SELECT * FROM users WHERE id = $1;

-- name: GetUserByEmail :one
SELECT * FROM users WHERE email = $1;
