-- name: UserGetByDiscordIden :one
SELECT *
FROM users
WHERE discord_iden = $1;

-- name: UserCreate :one
INSERT INTO users (discord_iden, username, biller_name, picture_url)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: UserUpdate :one
UPDATE users
SET biller_name = sqlc.narg(biller_name),
    picture_url = sqlc.narg(picture_url),
    username = sqlc.narg(username)
WHERE id = sqlc.narg(id)
RETURNING *;

-- name: UserGetById :one
SELECT *
FROM users
WHERE id = $1;