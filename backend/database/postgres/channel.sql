-- name: ChannelGetByDiscordIden :one
SELECT *
FROM channels
WHERE discord_iden = $1;

-- name: ChannelCreate :one
INSERT INTO channels (server_id, discord_iden, name, channel_type, config)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: ChannelListByServerId :many
SELECT *
FROM channels
WHERE server_id = $1
ORDER BY created_at;