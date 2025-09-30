-- name: ServerGetByDiscordIden :one
SELECT *
FROM servers
WHERE discord_iden = $1;

-- name: ServerCreate :one
INSERT INTO servers (discord_iden, name, icon_url, owner_id, config)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: ServerUpdate :one
UPDATE servers
SET name = sqlc.narg(name),
    icon_url = sqlc.narg(icon_url),
    owner_id = sqlc.narg(owner_id),
    config = sqlc.narg(config)
WHERE id = sqlc.narg(id)
RETURNING *;