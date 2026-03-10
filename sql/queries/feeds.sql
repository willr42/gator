-- name: CreateFeed :one
INSERT INTO feeds (id, created_at, updated_at, name, url, user_id)
VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    $6
)
RETURNING *;

-- name: GetFeeds :many
SELECT feeds.name, feeds.url, users.name FROM feeds INNER JOIN users ON feeds.user_id = users.id;

-- name: GetFeedByUrl :one
SELECT feeds.id, feeds.name, feeds.url FROM feeds WHERE feeds.url = $1;

-- name: MarkFeedFetched :one
UPDATE feeds SET last_fetched_at = $1 WHERE feeds.id = $2 RETURNING *;

-- name: GetNextFeedToFetch :one
SELECT id, name, url FROM feeds ORDER BY last_fetched_at NULLS FIRST LIMIT 1;