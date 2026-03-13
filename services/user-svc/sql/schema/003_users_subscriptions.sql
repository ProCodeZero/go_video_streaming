-- +goose Up
CREATE TABLE users_subscriptions (
    uuid UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_uuid UUID NOT NULL,
    plan_uuid UUID NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'cancelled', 'expired', 'grace_period')),
    started_at TIMESTAMP NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_users_subscriptions_user
        FOREIGN KEY (user_uuid)
        REFERENCES users(uuid)
        ON DELETE CASCADE
        ON UPDATE CASCADE,
    CONSTRAINT fk_users_subscriptions_plan
        FOREIGN KEY (plan_uuid)
        REFERENCES subscription_plans(uuid)
        ON DELETE RESTRICT
        ON UPDATE CASCADE
);

-- +goose Down
DROP TABLE users_subscriptions;
