package userProcedure

import (
	"backend/generate/psql"
	"backend/type/common"
	"context"

	"github.com/bsthun/gut"
)

type Server interface {
	GetUser(ctx context.Context, discordIden string) (*psql.User, *gut.ErrorInstance)
	CreateUser(ctx context.Context, discordIden, username, billerName string, pictureUrl *string) (*psql.User, *gut.ErrorInstance)
}

type Service struct {
	database common.Database
}

func Serve(database common.Database) Server {
	return &Service{
		database: database,
	}
}
