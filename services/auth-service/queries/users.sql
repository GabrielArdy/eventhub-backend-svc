-- name: InsertUser :one
INSERT INTO users (first_name, middle_name, last_name, name_confirmed, date_of_birth, email, password_hash, role, status, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
RETURNING *;

-- name: UpdateUser :exec
UPDATE users SET
    first_name = $2,
    middle_name = $3,
    last_name = $4,
    name_confirmed = $5,
    date_of_birth = $6,
    avatar_url = $7,
    password_hash = $8,
    role = $9,
    status = $10,
    org_id = $11,
    failed_login_attempts = $12,
    last_failed_login_at = $13,
    locked_until = $14,
    updated_at = $15
WHERE id = $1;

-- name: GetUserByID :one
SELECT * FROM users WHERE id = $1;

-- name: GetUserByEmail :one
SELECT * FROM users WHERE email = $1;
