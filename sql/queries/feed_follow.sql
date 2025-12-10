-- name: CreateFeedFollow :one
WITH inserted_feed_follow AS (
    INSERT INTO feed_follows (user_id, feed_id) 
    VALUES (
        $1,
        $2
    ) 
    RETURNING *
)
SELECT 
    inserted_feed_follow.*,
    users.name as user_name,
    feeds.url as feed_url
FROM inserted_feed_follow 
INNER JOIN users ON users.id = inserted_feed_follow.user_id 
INNER JOIN feeds ON feeds.id = inserted_feed_follow.feed_id;

-- name: GetFeedFollowsByUserId :many
SELECT ff.id, u.name as user_name, f.name as feed_name, f.url as feed_url 
FROM feed_follows ff
INNER JOIN users u ON u.id = ff.user_id
INNER JOIN feeds f ON f.id = ff.feed_id
WHERE u.id = $1;

-- name: DeleteFeedFollow :exec
DELETE FROM feed_follows ff WHERE ff.user_id = $1 AND ff.feed_id = $2;