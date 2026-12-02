-- name: CreateFeed :one
INSERT INTO feeds (name, url, user_id) VALUES
($1, $2, $3)
RETURNING *;

-- name: GetFeeds :many
SELECT * FROM feeds;

-- name: GetNextFeedsToFetch :many
SELECT * FROM feeds
order by last_fetched asc nulls first
limit $1;

-- name: UpdateFeedLastFetched :one
UPDATE feeds
SET last_fetched = NOW(),
updated_at = NOW()
WHERE id = $1
returning *;