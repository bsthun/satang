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

-- name: PaymentListByUserToBiller :many
SELECT p.*,
       COALESCE(SUM(pu.amount), 0)::DECIMAL AS total_usage_amount
FROM payments p
LEFT JOIN payment_usages pu ON p.id = pu.payment_id
LEFT JOIN recurring_round_recipients rrr ON pu.tx_id = rrr.id AND pu.tx_type = 'recurring'
LEFT JOIN recurring_rounds rr ON rrr.recurring_round_id = rr.id
LEFT JOIN recurrings r ON rr.recurring_id = r.id
WHERE p.user_id = $1 AND (r.biller_id = $2 OR r.biller_id IS NULL)
GROUP BY p.id
ORDER BY p.created_at DESC
LIMIT 10;

-- name: PaymentTotalStatsByUserToBiller :one
SELECT COUNT(p.id)::BIGINT AS payment_count,
       COALESCE(SUM(p.amount), 0)::DECIMAL AS total_amount
FROM payments p
LEFT JOIN payment_usages pu ON p.id = pu.payment_id
LEFT JOIN recurring_round_recipients rrr ON pu.tx_id = rrr.id AND pu.tx_type = 'recurring'
LEFT JOIN recurring_rounds rr ON rrr.recurring_round_id = rr.id
LEFT JOIN recurrings r ON rr.recurring_id = r.id
WHERE p.user_id = $1 AND (r.biller_id = $2 OR r.biller_id IS NULL);

-- name: PaymentGetLatest :one
SELECT *
FROM payments
WHERE user_id = $1
ORDER BY created_at DESC
LIMIT 1;

-- name: PaymentGetRemainingByUser :many
SELECT p.*,
       COALESCE(SUM(pu.amount), 0)::DECIMAL AS total_used_amount
FROM payments p
LEFT JOIN payment_usages pu ON p.id = pu.payment_id
WHERE p.user_id = $1 AND p.status = 'remaining'
GROUP BY p.id
ORDER BY p.created_at ASC;