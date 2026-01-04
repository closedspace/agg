-- name: CreateFeedFollow :one
INSERT INTO feed_follows (id, created_at, updated_at, user_id, feed_id)
VALUES (
    $1,
    $2,
    $3,
    $4,
    $5
)
RETURNING feed_follows.*,
(SELECT name FROM users WHERE users.id = feed_follows.user_id) AS user_name,
(SELECT name FROM feed WHERE feed.id = feed_follows.feed_id) AS feed_name;

-- name: DeleteFeedFollow :exec
DELETE FROM feed_follows WHERE user_id = $1 AND feed_id = $2;

-- name: GetFeedFollowsForUser :many
SELECT *, feed.name as name from feed_follows JOIN feed on feed_follows.feed_id = feed.id WHERE feed_follows.user_id = $1;
