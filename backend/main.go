package main

import (
	"backend/common/config"
	"backend/common/database"
	"backend/common/discord"
	"backend/common/openai"
	"backend/handle"
	openaiProcedure "backend/procedure/openai"
	paymentProcedure "backend/procedure/payment"
	recurringProcedure "backend/procedure/recurring"
	userProcedure "backend/procedure/user"
	"backend/type/common"
	"embed"

	"go.uber.org/fx"
)

//go:embed database/postgres/migration/*.sql
var migration embed.FS

func main() {
	fx.New(
		fx.Provide(
			func() common.MigrationFS {
				return migration
			},
			config.Init,
			database.Init,
			openai.Init,
			discord.Init,
			openaiProcedure.Init,
			userProcedure.Serve,
			recurringProcedure.Serve,
			paymentProcedure.Serve,
			handle.Handle,
		),
		fx.Invoke(
			func(h *handle.Handler) {
			},
		),
	).Run()
}
