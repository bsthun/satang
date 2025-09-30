-- name: RecurringCreate :one
INSERT INTO recurrings (biller_id, server_id, name, amount, config)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: RecurringGetByNameAndServer :one
SELECT *
FROM recurrings
WHERE name = $1 AND server_id = $2;

-- name: RecurringGetById :one
SELECT *
FROM recurrings
WHERE id = $1;

-- name: RecurringListByBiller :many
SELECT *
FROM recurrings
WHERE biller_id = $1
ORDER BY created_at DESC;

-- name: RecurringUpdate :one
UPDATE recurrings
SET amount = sqlc.narg(amount),
    config = sqlc.narg(config)
WHERE id = sqlc.narg(id)
RETURNING *;

-- name: RecurringListByServer :many
SELECT sqlc.embed(recurrings),
       sqlc.embed(users),
       (SELECT COUNT(*)::BIGINT FROM recurring_recipients WHERE recurring_recipients.recurring_id = recurrings.id AND ended = false) AS active_recipient_count
FROM recurrings
JOIN users ON recurrings.biller_id = users.id
WHERE recurrings.server_id = $1
ORDER BY recurrings.created_at DESC;