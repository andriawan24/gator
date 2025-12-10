-- name: CreateFeed :one
INSERT INTO feeds (name, url, user_id) 
VALUES (
    $1, 
    $2, 
    $3
) 
RETURNING *;

-- name: GetFeeds :many
SELECT f.id, f.name, f.url, f.user_id, u.name as user_name FROM feeds f INNER JOIN users u ON f.user_id = u.id;

-- name: FindFeedByUrl :one
SELECT * FROM feeds f WHERE f.url = $1;

-- name: MarkFeedFetched :one
UPDATE 
    feeds 
SET updated_at = NOW(), last_fetched_at = NOW() 
WHERE id = $1 
RETURNING *;

-- name: GetNextFeedToFetch :one
SELECT * FROM feeds ORDER BY last_fetched_at ASC NULLS FIRST;