package recurringProcedure

import (
	"backend/generate/psql"
	"context"

	"github.com/bsthun/gut"
	"github.com/shopspring/decimal"
)

func (r *Service) CreateRecurring(ctx context.Context, billerId, serverId uint64, name string, amount float64) (*psql.Recurring, *gut.ErrorInstance) {
	// * check if recurring already exists
	existing, _ := r.database.P().RecurringGetByNameAndServer(ctx, &psql.RecurringGetByNameAndServerParams{
		Name:     &name,
		ServerId: &serverId,
	})
	if existing.Id != nil {
		return nil, gut.Err(false, "recurring payment with this name already exists", nil)
	}

	// * create recurring
	amountStr := decimal.NewFromFloat(amount).String()
	recurring, err := r.database.P().RecurringCreate(ctx, &psql.RecurringCreateParams{
		BillerId: &billerId,
		ServerId: &serverId,
		Name:     &name,
		Amount:   &amountStr,
		Config:   []byte("{}"),
	})
	if err != nil {
		return nil, gut.Err(false, "failed to create recurring payment", err)
	}

	return &recurring, nil
}
