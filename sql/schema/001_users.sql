-- +goose Up
CREATE TABLE users(
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NUll DEFAULT NOW(),
    name varchar NOT NULL UNIQUE
);

-- +goose Down
DROP TABLE users;