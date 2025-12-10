-- +goose Up
CREATE TABLE posts(
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NUll DEFAULT NOW(),
    published_at TIMESTAMP NOT NUll,
    title VARCHAR NOT NULL UNIQUE,
    url VARCHAR NOT NULL UNIQUE,
    description VARCHAR NOT NULL UNIQUE,
    feed_id UUID NOT NULL REFERENCES feeds(id) ON DELETE CASCADE ON UPDATE CASCADE
);

-- +goose Down
DROP TABLE posts;