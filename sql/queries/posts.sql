-- name: InsertPost :one
INSERT INTO posts (title, description, url, published_at, feed_id)
VALUES (
    $1,
    $2,
    $3,
    $4,
    $5
)
RETURNING *;

-- name: GetPostsForUser :many
SELECT * FROM posts p 
INNER JOIN feeds f ON f.id = p.feed_id 
ORDER BY p.published_at DESC
LIMIT $1;