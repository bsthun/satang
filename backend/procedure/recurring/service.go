package recurringProcedure

import (
	"backend/generate/psql"
	paymentProcedure "backend/procedure/payment"
	"backend/type/common"
	"backend/type/payload"
	"context"

	"github.com/bsthun/gut"
)

type Server interface {
	RecurringCreate(ctx context.Context, billerId, serverId uint64, name string, amount float64) (*psql.Recurring, *gut.ErrorInstance)
	RecurringSnap(ctx context.Context, recurringId uint64) (*payload.RecurringSnapResult, *gut.ErrorInstance)
	RecipientAdd(ctx context.Context, recurringId, recipientId uint64, amount float64) *gut.ErrorInstance
	RecipientRemove(ctx context.Context, recurringId, recipientId uint64) *gut.ErrorInstance
}

type Service struct {
	database         common.Database
	paymentProcedure paymentProcedure.Server
}

func Serve(database common.Database, paymentProcedure paymentProcedure.Server) Server {
	return &Service{
		database:         database,
		paymentProcedure: paymentProcedure,
	}
}
