-- name: PaymentUsageCreate :one
INSERT INTO payment_usages (payment_id, tx_type, tx_id, amount)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: PaymentUsageListByPayment :many
SELECT *
FROM payment_usages
WHERE payment_id = $1
ORDER BY created_at;

-- name: PaymentUsageSumByPayment :one
SELECT COALESCE(SUM(amount), 0)::DECIMAL AS total
FROM payment_usages
WHERE payment_id = $1;