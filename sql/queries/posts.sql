-- name: CreatePost :one
INSERT INTO posts (name, url, feed_id, description, published_at) VALUES
($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetFollowedPosts :many
SELECT posts.* FROM posts
JOIN feeds ON posts.feed_id = feeds.id
WHERE feeds.user_id = $1
LIMIT 5;