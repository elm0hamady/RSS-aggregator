-- name: CreateFeedFollow :one
INSERT INTO feedfollows (user_id, feed_id) VALUES
($1, $2)
RETURNING *;

-- name: GetFeedFollowsByUserID :many
SELECT * FROM feedfollows WHERE user_id = $1;

-- name: DeleteFeedFollow :exec
DELETE FROM feedfollows WHERE user_id = $1 AND id = $2;