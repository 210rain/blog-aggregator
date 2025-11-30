-- name: CreateFeedFollow :many
INSERT INTO feed_follows (id, created_at, updated_at, user_id, feed_id)
VALUES (
    $1,
    $2,
    $3,
    $4,
    $5
)
RETURNING *, 
(SELECT name from users where id = $4 LIMIT 1) AS name, 
(SELECT name from feeds where id = $5 LIMIT 1) AS feed;

-- name: GetFeedFollowsForUser :many
SELECT
    ff.*,
    f.name AS feed_name,
    u.name AS user_name
FROM
    feed_follows ff -- Use a short alias 'ff' for feed_follows
INNER JOIN
    users u ON u.id = ff.user_id
INNER JOIN
    feeds f ON f.id = ff.feed_id
WHERE
    ff.user_id = $1;

-- name: DeleteFeedFollow :exec
WITH rows_to_delete AS (
SELECT
    f.id AS feed_id
FROM feed_follows ff
INNER JOIN
    feeds f on f.id = ff.feed_id
WHERE f.url = $1
)
DELETE FROM 
    feed_follows
WHERE
    feed_follows.feed_id IN (select feed_id FROM rows_to_delete);