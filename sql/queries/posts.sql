-- name: CreatePost :one
INSERT INTO posts (name, url, feed_id, description, published_at) VALUES
($1, $2, $3, $4, $5)
RETURNING *;
