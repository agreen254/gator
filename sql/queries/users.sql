-- name: CreateUser :one
INSERT INTO users (id, name)
VALUES ( $1, $2 )
RETURNING *;

-- name: GetUser :one
SELECT * FROM users
WHERE users.name = $1;

-- name: GetUsers :many
SELECT name FROM users ORDER BY name;

-- name: Reset :exec
TRUNCATE TABLE users, feeds;

-- name: CreateFeed :one
INSERT INTO feeds (id, name, url, user_id)
VALUES ( $1, $2, $3, $4 )
RETURNING *;

-- name: GetFeeds :many
SELECT feeds.name, feeds.url, users.name AS created_by
FROM feeds
INNER JOIN users
ON feeds.user_id = users.id
ORDER BY users.name;