package handle

import (
	"context"

	"github.com/bwmarrin/discordgo"
)

// HandleRegister creates or updates a user with a biller name
func (r *Handler) HandleRegister(s *discordgo.Session, i *discordgo.InteractionCreate) error {
	// * get options
	options := i.ApplicationCommandData().Options[0].Options
	if len(options) == 0 {
		return r.respondError(s, i, "missing biller name")
	}

	billerName := options[0].StringValue()

	// * get user info
	user := i.Member.User
	avatar := user.AvatarURL("")

	// * create or update user
	_, er := r.user.CreateUser(context.Background(), user.ID, user.Username, billerName, &avatar)
	if er != nil {
		return r.respondError(s, i, er.Error())
	}

	// * respond success
	return s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: "✅ Successfully registered with biller name: " + billerName,
			Flags:   discordgo.MessageFlagsEphemeral,
		},
	})
}
