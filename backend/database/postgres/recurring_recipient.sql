-- name: RecurringRecipientCreate :one
INSERT INTO recurring_recipients (recurring_id, recipient_id, amount, ended)
VALUES ($1, $2, $3, $4)
ON CONFLICT (recurring_id, recipient_id) 
DO UPDATE SET 
    amount = EXCLUDED.amount,
    ended = EXCLUDED.ended
RETURNING *;

-- name: RecurringRecipientDelete :exec
DELETE FROM recurring_recipients
WHERE recurring_id = $1 AND recipient_id = $2;

-- name: RecurringRecipientListByRecurring :many
SELECT sqlc.embed(recurring_recipients), sqlc.embed(users)
FROM recurring_recipients
JOIN users ON recurring_recipients.recipient_id = users.id
WHERE recurring_recipients.recurring_id = $1 AND recurring_recipients.ended = FALSE
ORDER BY recurring_recipients.created_at;

-- name: RecurringRecipientGetByRecurringAndRecipient :one
SELECT *
FROM recurring_recipients
WHERE recurring_id = $1 AND recipient_id = $2;