-- name: CreatePost :one
INSERT INTO
    posts (id, created_at, updated_at,
            title, url, description, published_at, feed_id)
VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    $6,
    $7,
    $8
)
RETURNING *;

-- name: GetPostsForUser :many
WITH followed_feeds AS (
    SELECT id FROM feeds WHERE feeds.user_id = $1
)
SELECT posts.id, posts.title, posts.url, posts.description, posts.published_at
FROM posts
INNER JOIN feeds ON followed_feeds.id = feeds.id
ORDER BY published_at
LIMIT $2
;