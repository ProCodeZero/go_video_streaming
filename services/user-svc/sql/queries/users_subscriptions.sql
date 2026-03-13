-- name: CreateUserSubscription :one
INSERT INTO users_subscriptions (uuid, user_uuid, plan_uuid, status, started_at, expires_at, created_at, updated_at)
VALUES (
    gen_random_uuid(),
    $1,
    $2,
    $3,
    NOW(),
    $4,
    NOW(),
    NOW()
)
RETURNING *;

-- name: GetActiveSubscriptionByUserUUID :one
SELECT *
FROM users_subscriptions
WHERE user_uuid = $1
  AND status = 'active'
  AND expires_at > NOW()
ORDER BY created_at DESC
LIMIT 1;

-- name: UpdateSubscriptionStatus :exec
UPDATE users_subscriptions
SET
    status = $2,
    updated_at = NOW()
WHERE uuid = $1;

-- name: ListSubscriptionsByUserUUID :many
SELECT *
FROM users_subscriptions
WHERE user_uuid = $1
ORDER BY created_at DESC;
