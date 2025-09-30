package recurringProcedure

import (
	"backend/generate/psql"
	"context"

	"github.com/bsthun/gut"
)

func (r *Service) SnapRecurring(ctx context.Context, recurringId uint64) (*psql.RecurringRound, *gut.ErrorInstance) {
	// * get recurring
	recurring, err := r.database.P().RecurringGetById(ctx, &recurringId)
	if err != nil {
		return nil, gut.Err(false, "failed to get recurring", err)
	}

	// * begin transaction
	tx, querier := r.database.Ptx(ctx, nil)
	defer func() {
		if r := recover(); r != nil {
			_ = tx.Rollback()
		}
	}()

	// * create recurring round
	clearedPtr := false
	round, err := querier.RecurringRoundCreate(ctx, &psql.RecurringRoundCreateParams{
		RecurringId: &recurringId,
		Amount:      recurring.Amount,
		Cleared:     &clearedPtr,
	})
	if err != nil {
		_ = tx.Rollback()
		return nil, gut.Err(false, "failed to create recurring round", err)
	}

	// * get all recipients
	recipients, err := querier.RecurringRecipientListByRecurring(ctx, &recurringId)
	if err != nil {
		_ = tx.Rollback()
		return nil, gut.Err(false, "failed to get recipients", err)
	}

	// * create round recipients
	for _, recipient := range recipients {
		paidPtr := false
		_, err = querier.RecurringRoundRecipientCreate(ctx, &psql.RecurringRoundRecipientCreateParams{
			RecurringRoundId: round.Id,
			RecipientId:      recipient.RecurringRecipient.RecipientId,
			Amount:           recipient.RecurringRecipient.Amount,
			Paid:             &paidPtr,
		})
		if err != nil {
			_ = tx.Rollback()
			return nil, gut.Err(false, "failed to create round recipient", err)
		}
	}

	// * commit transaction
	if err := tx.Commit(); err != nil {
		return nil, gut.Err(false, "failed to commit transaction", err)
	}

	return &round, nil
}
