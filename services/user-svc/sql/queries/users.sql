-- name: CreateUser :one
INSERT INTO users (uuid, email, password_hash, role, is_active, created_at, updated_at)
VALUES (
    gen_random_uuid(),
    $1,
    $2,
    $3,
    $4,
    NOW(),
    NOW()
)
RETURNING uuid, email, password_hash, role, is_active, created_at, updated_at;

-- name: GetUserByEmail :one
SELECT uuid, email, password_hash, role, is_active, created_at, updated_at
FROM users
WHERE email = $1;

-- name: GetUserByUUID :one
SELECT uuid, email, password_hash, role, is_active, created_at, updated_at
FROM users
WHERE uuid = $1;

-- name: UpdateUser :one
UPDATE users
SET
    email = COALESCE($2, email),
    password_hash = COALESCE($3, password_hash),
    role = COALESCE($4, role),
    is_active = COALESCE($5, is_active),
    updated_at = NOW()
WHERE uuid = $1
RETURNING uuid, email, password_hash, role, is_active, created_at, updated_at;

-- name: DeleteUser :exec
DELETE FROM users
WHERE uuid = $1;
