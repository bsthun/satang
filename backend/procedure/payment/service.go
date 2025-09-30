package paymentProcedure

import (
	openaiProcedure "backend/procedure/openai"
	"backend/type/common"
	"backend/type/payload"
	"context"

	"github.com/bsthun/gut"
)

type Server interface {
	ProcessPayment(ctx context.Context, userId uint64, billerId uint64, slipUrl string) (*payload.PaymentProcessResult, *gut.ErrorInstance)
	CalculateBalance(ctx context.Context, userId uint64, billerId uint64) (*payload.PaymentProcessResult, *gut.ErrorInstance)
}

type Service struct {
	database common.Database
	openai   *openaiProcedure.Service
}

func Serve(database common.Database, openai *openaiProcedure.Service) Server {
	return &Service{
		database: database,
		openai:   openai,
	}
}
