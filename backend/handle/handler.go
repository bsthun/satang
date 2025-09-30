package handle

import (
	"backend/common/config"
	"backend/common/discord"
	paymentProcedure "backend/procedure/payment"
	recurringProcedure "backend/procedure/recurring"
	userProcedure "backend/procedure/user"
	"backend/type/common"
)

type Handler struct {
	config    *config.Config
	database  common.Database
	user      userProcedure.Server
	recurring recurringProcedure.Server
	payment   paymentProcedure.Server
}

func Handle(
	config *config.Config,
	database common.Database,
	discord *discord.Discord,
	user userProcedure.Server,
	recurring recurringProcedure.Server,
	payment paymentProcedure.Server,
) *Handler {
	h := &Handler{
		config:    config,
		database:  database,
		user:      user,
		recurring: recurring,
		payment:   payment,
	}

	// * register handlers
	discord.RegisterHandler("register", h)
	discord.RegisterHandler("recurring", h)
	discord.RegisterHandler("payment", h)

	return h
}
