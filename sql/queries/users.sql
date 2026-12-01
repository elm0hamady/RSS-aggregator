-- name: CreateUser :one
INSERT INTO users (username, email, name, api_key) VALUES
($1, $2, $3, encode(gen_random_bytes(32), 'hex'))
RETURNING *;

-- name: GetUserByName :one
SELECT * FROM users WHERE username = $1;

-- name: GetUserByAPIKey :one
SELECT * FROM users WHERE api_key = $1;