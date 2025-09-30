-- name: PaymentCreate :one
INSERT INTO payments (reference_no, user_id, amount, status)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: PaymentGetById :one
SELECT *
FROM payments
WHERE id = $1;

-- name: PaymentUpdate :one
UPDATE payments
SET status = sqlc.narg(status)
WHERE id = sqlc.narg(id)
RETURNING *;

-- name: PaymentListByUser :many
SELECT *
FROM payments
WHERE user_id = $1
ORDER BY created_at DESC;