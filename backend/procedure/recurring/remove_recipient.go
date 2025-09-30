package recurringProcedure

import (
	"backend/generate/psql"
	"context"

	"github.com/bsthun/gut"
)

func (r *Service) RemoveRecipient(ctx context.Context, recurringId, recipientId uint64) *gut.ErrorInstance {
	// * remove recipient
	err := r.database.P().RecurringRecipientDelete(ctx, &psql.RecurringRecipientDeleteParams{
		RecurringId: &recurringId,
		RecipientId: &recipientId,
	})
	if err != nil {
		return gut.Err(false, "failed to remove recipient", err)
	}

	return nil
}
