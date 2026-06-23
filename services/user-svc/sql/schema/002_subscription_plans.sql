-- +goose Up
CREATE TABLE subscription_plans (
    uuid UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(50) NOT NULL UNIQUE,
    description TEXT NOT NULL,
    price_cents INTEGER NOT NULL CHECK (price_cents >= 0),
    max_resolution VARCHAR(10) NOT NULL CHECK (max_resolution IN ('360p', '720p', '1080p', '2K', '4K')),
    duration_days INTEGER NOT NULL CHECK (duration_days > 0),
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- +goose Down
DROP TABLE subscription_plans;
