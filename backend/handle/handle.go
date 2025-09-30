package handle

import (
	"github.com/bwmarrin/discordgo"
)

func (r *Handler) Handle(s *discordgo.Session, i *discordgo.InteractionCreate) error {
	// * get main command options
	options := i.ApplicationCommandData().Options
	if len(options) == 0 {
		return r.respondError(s, i, "no command provided")
	}

	// * route to appropriate handler
	command := options[0].Name
	switch command {
	case "register":
		return r.HandleRegister(s, i)
	case "recurring":
		return r.HandleRecurring(s, i)
	case "payment":
		return r.HandlePayment(s, i)
	default:
		return r.respondError(s, i, "unknown command")
	}
}

func (r *Handler) respondError(s *discordgo.Session, i *discordgo.InteractionCreate, message string) error {
	return s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: "❌ " + message,
			Flags:   discordgo.MessageFlagsEphemeral,
		},
	})
}
