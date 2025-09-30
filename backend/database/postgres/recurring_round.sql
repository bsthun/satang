-- name: RecurringRoundCreate :one
INSERT INTO recurring_rounds (recurring_id, amount, cleared)
VALUES ($1, $2, $3)
RETURNING *;

-- name: RecurringRoundGetById :one
SELECT *
FROM recurring_rounds
WHERE id = $1;

-- name: RecurringRoundListByRecurring :many
SELECT *
FROM recurring_rounds
WHERE recurring_id = $1
ORDER BY created_at DESC;

-- name: RecurringRoundUpdate :one
UPDATE recurring_rounds
SET cleared = sqlc.narg(cleared)
WHERE id = sqlc.narg(id)
RETURNING *;