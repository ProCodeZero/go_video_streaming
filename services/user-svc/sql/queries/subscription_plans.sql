-- name: CreateSubscriptionPlan :one
INSERT INTO subscription_plans (uuid, name, description, price_cents, max_resolution, duration_days, created_at, updated_at)
VALUES (
    gen_random_uuid(),
    $1,
    $2,
    $3,
    $4,
    $5,
    NOW(),
    NOW()
)
RETURNING *;

-- name: GetSubscriptionPlanByUUID :one
SELECT *
FROM subscription_plans
WHERE uuid = $1;

-- name: GetSubscriptionPlanByName :one
SELECT *
FROM subscription_plans
WHERE name = $1;

-- name: ListSubscriptionPlans :many
SELECT *
FROM subscription_plans
ORDER BY price_cents ASC;
