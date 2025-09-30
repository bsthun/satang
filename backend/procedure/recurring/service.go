package recurringProcedure

import (
	"backend/generate/psql"
	"backend/type/common"
	"context"

	"github.com/bsthun/gut"
)

type Server interface {
	CreateRecurring(ctx context.Context, billerId, serverId uint64, name string, amount float64) (*psql.Recurring, *gut.ErrorInstance)
	AddRecipient(ctx context.Context, recurringId, recipientId uint64, amount float64) *gut.ErrorInstance
	RemoveRecipient(ctx context.Context, recurringId, recipientId uint64) *gut.ErrorInstance
	SnapRecurring(ctx context.Context, recurringId uint64) (*psql.RecurringRound, *gut.ErrorInstance)
}

type Service struct {
	database common.Database
}

func Serve(database common.Database) Server {
	return &Service{
		database: database,
	}
}
