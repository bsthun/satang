package recurringProcedure

import (
	"backend/generate/psql"
	"context"

	"github.com/bsthun/gut"
	"github.com/shopspring/decimal"
)

func (r *Service) RecipientAdd(ctx context.Context, recurringId, recipientId uint64, amount float64) *gut.ErrorInstance {
	// * add or update recipient
	amountStr := decimal.NewFromFloat(amount).String()
	endedPtr := false
	_, err := r.database.P().RecurringRecipientCreate(ctx, &psql.RecurringRecipientCreateParams{
		RecurringId: &recurringId,
		RecipientId: &recipientId,
		Amount:      &amountStr,
		Ended:       &endedPtr,
	})
	if err != nil {
		return gut.Err(false, "failed to add recipient", err)
	}

	return nil
}
