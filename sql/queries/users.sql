-- name: CreateUser :one
INSERT INTO users (id, created_at, updated_at, name)
VALUES (
    $1,
    $2,
    $3,
    $4
)
RETURNING *;

-- name: GetUser :one
SELECT * FROM users
where name = $1 LIMIT 1;

-- name: GetUserFromID :one
SELECT * FROM users
where id = $1 LIMIT 1;

-- name: GetUsers :many
select * from users;

-- name: DeleteUsers :exec
DELETE FROM users;