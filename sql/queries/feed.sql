-- name: CreateFeed :one
INSERT INTO feed (id, created_at, updated_at, name, url, user_id)
VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    $6
)
RETURNING *;

-- name: GetAllFeeds :many
SELECT * from feed;

-- name: FindFeedByUrl :one
SELECT * from feed where feed.url = $1;

-- name: GetAllFeedsWithUser :many
SELECT feed.*, users.name from feed JOIN users on feed.user_id = users.id;

-- name: MarkFeedFetched :exec
UPDATE feed SET last_fetched_at = NOW(), updated_at = NOW() WHERE id = $1;

-- name: GetOldestFetchedFeedForUser :one
SELECT * FROM feed JOIN users on feed.user_id = users.id WHERE feed.user_id = $1 ORDER BY feed.last_fetched_at ASC NULLS FIRST LIMIT 1;
