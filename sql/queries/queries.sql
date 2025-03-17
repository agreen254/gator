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
TRUNCATE TABLE users, feeds, feed_follows, posts;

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

-- name: GetFeed :one
SELECT * FROM feeds WHERE feeds.url = $1;

-- name: MarkFeedFetched :one
UPDATE feeds
SET (last_fetched_at, updated_at) = ( NOW(), NOW() )
WHERE id = $1
RETURNING *;

-- name: GetNextFeedToFetch :one
SELECT * FROM feeds
ORDER BY last_fetched_at ASC NULLS FIRST, name LIMIT 1;

-- name: CreateFeedFollow :one
WITH inserted_feed_follow AS (
    INSERT INTO feed_follows ( id, user_id, feed_id )
    VALUES ( $1, $2, $3 )
    RETURNING *
)
SELECT 
    inserted_feed_follow.*,
    feeds.name as feed_name,
    users.name as user_name
FROM inserted_feed_follow
INNER JOIN users
ON inserted_feed_follow.user_id = users.id
INNER JOIN feeds
ON inserted_feed_follow.feed_id = feeds.id;

-- name: GetFeedFollowsForUser :many
SELECT feeds.name
FROM feed_follows
INNER JOIN feeds
ON feed_follows.feed_id = feeds.id
WHERE feed_follows.user_id = $1;

-- name: Unfollow :one
DELETE FROM feed_follows
WHERE feed_follows.feed_id IN (
    SELECT feeds.id FROM feeds WHERE feeds.url = $1
) AND feed_follows.user_id = $2
RETURNING *;

-- name: CreatePost :one
INSERT INTO posts ( id, title, url, description, published_at, feed_id )
VALUES ( $1, $2, $3, $4, $5, $6 )
RETURNING *;

-- name: GetPostsForUser :many
SELECT 
    title, 
    url, 
    description, 
    published_at 
FROM posts 
INNER JOIN feed_follows 
ON feed_follows.feed_id = posts.feed_id
WHERE feed_follows.user_id = $1
ORDER BY posts.published_at DESC, posts.title  
LIMIT $2;
