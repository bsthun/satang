package paymentProcedure

import (
	"backend/generate/psql"
	"backend/type/payload"
	"context"

	"github.com/bsthun/gut"
	"github.com/shopspring/decimal"
)

func (r *Service) CalculateBalance(ctx context.Context, userId uint64, billerId uint64) (*payload.PaymentProcessResult, *gut.ErrorInstance) {
	// * get all remaining payments by user
	remainingPayments, err := r.database.P().PaymentGetRemainingByUser(ctx, &userId)
	if err != nil {
		return nil, gut.Err(false, "failed to get remaining payments", err)
	}

	// * get unpaid recurring round recipients between user and biller
	unpaidRecipients, err := r.database.P().RecurringRoundRecipientGetUnpaidByBillerAndRecipient(ctx, &psql.RecurringRoundRecipientGetUnpaidByBillerAndRecipientParams{
		BillerId:    &billerId,
		RecipientId: &userId,
	})
	if err != nil {
		return nil, gut.Err(false, "failed to get unpaid recipients", err)
	}

	// * begin transaction
	tx, querier := r.database.Ptx(ctx, nil)
	defer func() {
		if r := recover(); r != nil {
			_ = tx.Rollback()
		}
	}()

	// * calculate total remaining balance from all payments
	totalRemainingBalance := decimal.Zero
	for _, payment := range remainingPayments {
		paymentAmount, err := decimal.NewFromString(*payment.Amount)
		if err != nil {
			_ = tx.Rollback()
			return nil, gut.Err(false, "failed to parse payment amount", err)
		}
		usedAmount, err := decimal.NewFromString(*payment.TotalUsedAmount)
		if err != nil {
			_ = tx.Rollback()
			return nil, gut.Err(false, "failed to parse used amount", err)
		}
		remainingFromPayment := paymentAmount.Sub(usedAmount)
		totalRemainingBalance = totalRemainingBalance.Add(remainingFromPayment)
	}

	// * process payment usages using remaining balance
	currentBalance := totalRemainingBalance
	paymentIndex := 0

	for _, recipient := range unpaidRecipients {
		if currentBalance.LessThanOrEqual(decimal.Zero) {
			break
		}

		// * calculate usage amount needed
		recipientAmount, err := decimal.NewFromString(*recipient.RecurringRoundRecipient.Amount)
		if err != nil {
			_ = tx.Rollback()
			return nil, gut.Err(false, "failed to parse recipient amount", err)
		}

		usageAmount := recipientAmount
		if currentBalance.LessThan(recipientAmount) {
			usageAmount = currentBalance
		}

		// * find which payment to use for this usage
		remainingToAllocate := usageAmount
		for paymentIndex < len(remainingPayments) && remainingToAllocate.GreaterThan(decimal.Zero) {
			payment := remainingPayments[paymentIndex]
			paymentAmount, _ := decimal.NewFromString(*payment.Amount)
			usedAmount, _ := decimal.NewFromString(*payment.TotalUsedAmount)
			availableFromPayment := paymentAmount.Sub(usedAmount)

			if availableFromPayment.LessThanOrEqual(decimal.Zero) {
				paymentIndex++
				continue
			}

			allocationFromThisPayment := remainingToAllocate
			if availableFromPayment.LessThan(remainingToAllocate) {
				allocationFromThisPayment = availableFromPayment
			}

			// * create payment usage
			allocationStr := allocationFromThisPayment.String()
			txTypeStr := "recurring"
			_, err = querier.PaymentUsageCreate(ctx, &psql.PaymentUsageCreateParams{
				PaymentId: payment.Id,
				TxType:    &txTypeStr,
				TxId:      recipient.RecurringRoundRecipient.Id,
				Amount:    &allocationStr,
			})
			if err != nil {
				_ = tx.Rollback()
				return nil, gut.Err(false, "failed to create payment usage", err)
			}

			remainingToAllocate = remainingToAllocate.Sub(allocationFromThisPayment)

			// * update payment status if depleted
			newUsedAmount := usedAmount.Add(allocationFromThisPayment)
			if newUsedAmount.Equal(paymentAmount) {
				status := "depleted"
				_, err = querier.PaymentUpdate(ctx, &psql.PaymentUpdateParams{
					Id:     payment.Id,
					Status: &status,
				})
				if err != nil {
					_ = tx.Rollback()
					return nil, gut.Err(false, "failed to update payment status", err)
				}
				paymentIndex++
			}
		}

		// * mark recipient as paid if full amount allocated
		if usageAmount.Equal(recipientAmount) {
			_, err = querier.RecurringRoundRecipientMarkPaid(ctx, recipient.RecurringRoundRecipient.Id)
			if err != nil {
				_ = tx.Rollback()
				return nil, gut.Err(false, "failed to mark recipient as paid", err)
			}
		}

		currentBalance = currentBalance.Sub(usageAmount)
	}

	// * commit transaction
	if err := tx.Commit(); err != nil {
		return nil, gut.Err(false, "failed to commit transaction", err)
	}

	// * get payment statistics and transaction history
	totalStats, err := r.database.P().PaymentTotalStatsByUserToBiller(ctx, &psql.PaymentTotalStatsByUserToBillerParams{
		UserId:   &userId,
		BillerId: &billerId,
	})
	if err != nil {
		return nil, gut.Err(false, "failed to get payment statistics", err)
	}

	// * get recent transactions
	recentPayments, err := r.database.P().PaymentListByUserToBiller(ctx, &psql.PaymentListByUserToBillerParams{
		UserId:   &userId,
		BillerId: &billerId,
	})
	if err != nil {
		return nil, gut.Err(false, "failed to get recent transactions", err)
	}

	// * map recent transactions
	recentTransactionsPtrs, _ := gut.Iterate(recentPayments, func(p psql.PaymentListByUserToBillerRow) (*payload.TransactionInfo, *gut.ErrorInstance) {
		amount, _ := decimal.NewFromString(*p.Amount)
		usageAmount, _ := decimal.NewFromString(*p.TotalUsageAmount)

		return &payload.TransactionInfo{
			Id:          *p.Id,
			Amount:      amount.InexactFloat64(),
			ReferenceNo: *p.ReferenceNo,
			Status:      *p.Status,
			CreatedAt:   *p.CreatedAt,
			IsJustDone:  false,
			UsageAmount: usageAmount.InexactFloat64(),
		}, nil
	})

	// * convert to slice
	recentTransactions := make([]payload.TransactionInfo, len(recentTransactionsPtrs))
	for i, ptr := range recentTransactionsPtrs {
		recentTransactions[i] = *ptr
	}

	// * convert remaining balance
	remainingBalanceFloat, _ := currentBalance.Float64()

	// * convert total payment amount
	totalAmountDecimal, _ := decimal.NewFromString(*totalStats.TotalAmount)
	totalAmountFloat, _ := totalAmountDecimal.Float64()

	// * create result
	result := &payload.PaymentProcessResult{
		PaymentDetected: nil,
		TotalPayments: &payload.TotalPaymentsInfo{
			Count:  int(*totalStats.PaymentCount),
			Amount: totalAmountFloat,
		},
		RemainingBalance:   remainingBalanceFloat,
		RecentTransactions: recentTransactions,
	}

	return result, nil
}
