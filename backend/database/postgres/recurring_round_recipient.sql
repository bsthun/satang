-- name: RecurringRoundRecipientCreate :one
INSERT INTO recurring_round_recipients (recurring_round_id, recipient_id, amount, paid)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: RecurringRoundRecipientListByRound :many
SELECT sqlc.embed(recurring_round_recipients), sqlc.embed(users)
FROM recurring_round_recipients
JOIN users ON recurring_round_recipients.recipient_id = users.id
WHERE recurring_round_recipients.recurring_round_id = $1
ORDER BY recurring_round_recipients.created_at;

-- name: RecurringRoundRecipientGetUnpaidByBillerAndRecipient :many
SELECT sqlc.embed(recurring_round_recipients), sqlc.embed(recurring_rounds), sqlc.embed(recurrings)
FROM recurring_round_recipients
JOIN recurring_rounds ON recurring_round_recipients.recurring_round_id = recurring_rounds.id
JOIN recurrings ON recurring_rounds.recurring_id = recurrings.id
WHERE recurrings.biller_id = $1 
  AND recurring_round_recipients.recipient_id = $2
  AND recurring_round_recipients.paid = FALSE
ORDER BY recurring_round_recipients.created_at;

-- name: RecurringRoundRecipientMarkPaid :one
UPDATE recurring_round_recipients
SET paid = TRUE
WHERE id = $1
RETURNING *;