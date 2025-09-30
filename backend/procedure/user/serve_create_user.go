package userProcedure

import (
	"backend/generate/psql"
	"context"

	"github.com/bsthun/gut"
)

func (r *Service) CreateUser(ctx context.Context, discordIden, username, billerName string, pictureUrl *string) (*psql.User, *gut.ErrorInstance) {
	// * check if user already exists
	existingUser, _ := r.database.P().UserGetByDiscordIden(ctx, &discordIden)
	if existingUser.Id != nil {
		// * update existing user
		updated, err := r.database.P().UserUpdate(ctx, &psql.UserUpdateParams{
			Id:         existingUser.Id,
			BillerName: &billerName,
			Username:   &username,
			PictureUrl: pictureUrl,
		})
		if err != nil {
			return nil, gut.Err(false, "failed to update user", err)
		}
		return &updated, nil
	}

	// * create new user
	user, err := r.database.P().UserCreate(ctx, &psql.UserCreateParams{
		DiscordIden: &discordIden,
		Username:    &username,
		BillerName:  &billerName,
		PictureUrl:  pictureUrl,
	})
	if err != nil {
		return nil, gut.Err(false, "failed to create user", err)
	}

	return &user, nil
}
