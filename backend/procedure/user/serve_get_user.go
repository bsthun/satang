package userProcedure

import (
	"backend/generate/psql"
	"context"
	"database/sql"
	"errors"

	"github.com/bsthun/gut"
)

func (r *Service) GetUser(ctx context.Context, discordIden string) (*psql.User, *gut.ErrorInstance) {
	// * get user by discord iden
	user, err := r.database.P().UserGetByDiscordIden(ctx, &discordIden)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, gut.Err(false, "user not registered, please use /satang register <BILLER_NAME> first", err)
		}
		return nil, gut.Err(false, "failed to get user", err)
	}

	return &user, nil
}
