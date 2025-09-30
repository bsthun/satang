package recurringProcedure

import (
	"backend/generate/psql"
	"backend/type/payload"
	"context"

	"github.com/bsthun/gut"
	"github.com/shopspring/decimal"
)

func (r *Service) RecurringSnap(ctx context.Context, recurringId uint64) (*payload.RecurringSnapResult, *gut.ErrorInstance) {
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

	// * get all recipients with user data for the round
	recipientsWithUser, err := r.database.P().RecurringRoundRecipientListByRound(ctx, round.Id)
	if err != nil {
		return nil, gut.Err(false, "failed to get recipients with user data", err)
	}

	// * process each recipient and collect payment information
	var processedPayments []payload.RecipientPayment
	var totalAmount float64

	for _, recipientRow := range recipientsWithUser {
		recipient := recipientRow.RecurringRoundRecipient
		user := recipientRow.User

		// * get payment balance for this recipient and biller
		balanceResult, er := r.paymentProcedure.CalculateBalance(ctx, *user.Id, *recurring.BillerId)
		if er != nil {
			return nil, er
		}

		// * calculate recipient amount
		recipientAmount, err := decimal.NewFromString(*recipient.Amount)
		if err != nil {
			return nil, gut.Err(false, "failed to parse recipient amount", err)
		}
		totalAmount += recipientAmount.InexactFloat64()

		// * determine payment status
		status := "unpaid"
		paidAmount := 0.0
		isFullyPaid := false

		if *recipient.Paid {
			status = "paid"
			paidAmount = recipientAmount.InexactFloat64()
			isFullyPaid = true
		} else if balanceResult.RemainingBalance > 0 {
			if balanceResult.RemainingBalance >= recipientAmount.InexactFloat64() {
				status = "can_be_paid"
				paidAmount = recipientAmount.InexactFloat64()
			} else {
				status = "partial_payment_available"
				paidAmount = balanceResult.RemainingBalance
			}
		}

		processedPayments = append(processedPayments, payload.RecipientPayment{
			RecipientName: *user.BillerName,
			Amount:        recipientAmount.InexactFloat64(),
			PaidAmount:    paidAmount,
			Status:        status,
			IsFullyPaid:   isFullyPaid,
		})
	}

	// * get final remaining balance for biller
	finalBalanceResult, er := r.paymentProcedure.CalculateBalance(ctx, *recurring.BillerId, *recurring.BillerId)
	if er != nil {
		finalBalanceResult = &payload.PaymentProcessResult{RemainingBalance: 0.0}
	}

	// * create result
	result := &payload.RecurringSnapResult{
		RoundId:            *round.Id,
		RecurringName:      *recurring.Name,
		TotalAmount:        totalAmount,
		RecipientCount:     len(processedPayments),
		ProcessedPayments:  processedPayments,
		RemainingBalance:   finalBalanceResult.RemainingBalance,
		RecentTransactions: []payload.TransactionInfo{},
	}

	if finalBalanceResult.RecentTransactions != nil {
		result.RecentTransactions = finalBalanceResult.RecentTransactions
	}

	return result, nil
}
