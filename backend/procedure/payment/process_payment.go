package paymentProcedure

import (
	"backend/generate/psql"
	"context"
	"fmt"
	"strings"

	"github.com/bsthun/gut"
	"github.com/shopspring/decimal"
)

func (r *Service) ProcessPayment(ctx context.Context, userId uint64, billerId uint64, slipUrl string) *gut.ErrorInstance {
	// * analyze slip with OpenAI
	prompt := fmt.Sprintf("Analyze this Thai payment slip image")

	slipData, err := r.openai.AnalyzeSlip(ctx, slipUrl, prompt)
	if err != nil {
		return gut.Err(false, "failed to analyze payment slip", err)
	}

	// * check if slip data is nil
	if slipData == nil {
		return gut.Err(false, "invalid Thai payment slip", nil)
	}

	// * begin transaction
	tx, querier := r.database.Ptx(ctx, nil)
	defer func() {
		if r := recover(); r != nil {
			_ = tx.Rollback()
		}
	}()

	// * create payment
	amountStr := decimal.NewFromFloat(slipData.Amount).String()
	statusStr := "remaining"
	payment, err := querier.PaymentCreate(ctx, &psql.PaymentCreateParams{
		ReferenceNo: &slipData.ReferenceNo,
		UserId:      &userId,
		Amount:      &amountStr,
		Status:      &statusStr,
	})
	if err != nil {
		_ = tx.Rollback()
		// * check if duplicate reference number
		if strings.Contains(err.Error(), "payments_reference_no_key") {
			return gut.Err(false, "payment with this reference number already exists", err)
		}
		return gut.Err(false, "failed to create payment", err)
	}

	// * get unpaid recurring round recipients
	unpaidRecipients, err := querier.RecurringRoundRecipientGetUnpaidByBillerAndRecipient(ctx, &psql.RecurringRoundRecipientGetUnpaidByBillerAndRecipientParams{
		BillerId:    &billerId,
		RecipientId: &userId,
	})
	if err != nil {
		_ = tx.Rollback()
		return gut.Err(false, "failed to get unpaid recipients", err)
	}

	// * process payment usages
	remainingAmount := decimal.NewFromFloat(slipData.Amount)
	for _, recipient := range unpaidRecipients {
		if remainingAmount.LessThanOrEqual(decimal.Zero) {
			break
		}

		// * calculate usage amount
		recipientAmount, err := decimal.NewFromString(*recipient.RecurringRoundRecipient.Amount)
		if err != nil {
			_ = tx.Rollback()
			return gut.Err(false, "failed to parse recipient amount", err)
		}

		usageAmount := recipientAmount
		if remainingAmount.LessThan(recipientAmount) {
			usageAmount = remainingAmount
		}

		// * create payment usage
		usageAmountStr := usageAmount.String()
		txTypeStr := "recurring"
		_, err = querier.PaymentUsageCreate(ctx, &psql.PaymentUsageCreateParams{
			PaymentId: payment.Id,
			TxType:    &txTypeStr,
			TxId:      recipient.RecurringRoundRecipient.Id,
			Amount:    &usageAmountStr,
		})
		if err != nil {
			_ = tx.Rollback()
			return gut.Err(false, "failed to create payment usage", err)
		}

		// * mark recipient as paid if full amount
		if usageAmount.Equal(recipientAmount) {
			_, err = querier.RecurringRoundRecipientMarkPaid(ctx, recipient.RecurringRoundRecipient.Id)
			if err != nil {
				_ = tx.Rollback()
				return gut.Err(false, "failed to mark recipient as paid", err)
			}
		}

		remainingAmount = remainingAmount.Sub(usageAmount)
	}

	// * update payment status
	status := "depleted"
	if remainingAmount.GreaterThan(decimal.Zero) {
		status = "remaining"
	}

	_, err = querier.PaymentUpdate(ctx, &psql.PaymentUpdateParams{
		Id:     payment.Id,
		Status: &status,
	})
	if err != nil {
		_ = tx.Rollback()
		return gut.Err(false, "failed to update payment status", err)
	}

	// * commit transaction
	if err := tx.Commit(); err != nil {
		return gut.Err(false, "failed to commit transaction", err)
	}

	return nil
}
