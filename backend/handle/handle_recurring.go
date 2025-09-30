package handle

import (
	"backend/generate/psql"
	"context"
	"fmt"
	"strconv"

	"github.com/bwmarrin/discordgo"
)

// HandleRecurring manages recurring payment operations
func (r *Handler) HandleRecurring(s *discordgo.Session, i *discordgo.InteractionCreate) error {
	// * get subcommand group options
	options := i.ApplicationCommandData().Options[0]
	subcommand := options.Options[0]

	switch subcommand.Name {
	case "create":
		return r.handleRecurringCreate(s, i, subcommand.Options)
	case "recipient":
		return r.handleRecurringRecipient(s, i, subcommand.Options)
	case "snap":
		return r.handleRecurringSnap(s, i, subcommand.Options)
	default:
		return r.respondError(s, i, "unknown recurring subcommand")
	}
}

func (r *Handler) handleRecurringCreate(s *discordgo.Session, i *discordgo.InteractionCreate, options []*discordgo.ApplicationCommandInteractionDataOption) error {
	// * extract options
	var name string
	var amount float64
	for _, opt := range options {
		switch opt.Name {
		case "name":
			name = opt.StringValue()
		case "amount":
			amount = opt.FloatValue()
		}
	}

	// * get biller user
	biller, er := r.user.GetUser(context.Background(), i.Member.User.ID)
	if er != nil {
		return r.respondError(s, i, er.Error())
	}

	// * get server
	server, err := r.database.P().ServerGetByDiscordIden(context.Background(), &i.GuildID)
	if err != nil {
		return r.respondError(s, i, "failed to get server")
	}

	// * create recurring
	_, er = r.recurring.CreateRecurring(context.Background(), *biller.Id, *server.Id, name, amount)
	if er != nil {
		return r.respondError(s, i, er.Error())
	}

	// * respond success
	return s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: fmt.Sprintf("✅ Created recurring payment '%s' with amount %.2f", name, amount),
		},
	})
}

func (r *Handler) handleRecurringRecipient(s *discordgo.Session, i *discordgo.InteractionCreate, options []*discordgo.ApplicationCommandInteractionDataOption) error {
	// * extract options
	var action, recurringName string
	var targetUser *discordgo.User
	for _, opt := range options {
		switch opt.Name {
		case "action":
			action = opt.StringValue()
		case "recurring_name":
			recurringName = opt.StringValue()
		case "user":
			targetUser = opt.UserValue(s)
		}
	}

	// * get biller user
	biller, er := r.user.GetUser(context.Background(), i.Member.User.ID)
	if er != nil {
		return r.respondError(s, i, er.Error())
	}

	// * get server
	server, err := r.database.P().ServerGetByDiscordIden(context.Background(), &i.GuildID)
	if err != nil {
		return r.respondError(s, i, "failed to get server")
	}

	// * get recurring
	recurring, err := r.database.P().RecurringGetByNameAndServer(context.Background(), &psql.RecurringGetByNameAndServerParams{
		Name:     &recurringName,
		ServerId: server.Id,
	})
	if err != nil {
		return r.respondError(s, i, "recurring payment not found")
	}

	// * verify ownership
	if *recurring.BillerId != *biller.Id {
		return r.respondError(s, i, "you are not the owner of this recurring payment")
	}

	// * get recipient user
	recipient, er := r.user.GetUser(context.Background(), targetUser.ID)
	if er != nil {
		// * create user if not exists
		avatar := targetUser.AvatarURL("")
		recipient, er = r.user.CreateUser(context.Background(), targetUser.ID, targetUser.Username, targetUser.Username, &avatar)
		if er != nil {
			return r.respondError(s, i, "failed to get recipient user")
		}
	}

	// * add or remove recipient
	if action == "add" {
		amount, _ := strconv.ParseFloat(*recurring.Amount, 64)
		er = r.recurring.AddRecipient(context.Background(), *recurring.Id, *recipient.Id, amount)
		if er != nil {
			return r.respondError(s, i, er.Error())
		}
		return s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: fmt.Sprintf("✅ Added %s to recurring payment '%s'", targetUser.Username, recurringName),
			},
		})
	} else {
		er = r.recurring.RemoveRecipient(context.Background(), *recurring.Id, *recipient.Id)
		if er != nil {
			return r.respondError(s, i, er.Error())
		}
		return s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: fmt.Sprintf("✅ Removed %s from recurring payment '%s'", targetUser.Username, recurringName),
			},
		})
	}
}

func (r *Handler) handleRecurringSnap(s *discordgo.Session, i *discordgo.InteractionCreate, options []*discordgo.ApplicationCommandInteractionDataOption) error {
	// * extract options
	var recurringName string
	for _, opt := range options {
		if opt.Name == "recurring_name" {
			recurringName = opt.StringValue()
		}
	}

	// * get biller user
	biller, er := r.user.GetUser(context.Background(), i.Member.User.ID)
	if er != nil {
		return r.respondError(s, i, er.Error())
	}

	// * get server
	server, err := r.database.P().ServerGetByDiscordIden(context.Background(), &i.GuildID)
	if err != nil {
		return r.respondError(s, i, "failed to get server")
	}

	// * get recurring
	recurring, err := r.database.P().RecurringGetByNameAndServer(context.Background(), &psql.RecurringGetByNameAndServerParams{
		Name:     &recurringName,
		ServerId: server.Id,
	})
	if err != nil {
		return r.respondError(s, i, "recurring payment not found")
	}

	// * verify ownership
	if *recurring.BillerId != *biller.Id {
		return r.respondError(s, i, "you are not the owner of this recurring payment")
	}

	// * create round
	round, er := r.recurring.SnapRecurring(context.Background(), *recurring.Id)
	if er != nil {
		return r.respondError(s, i, er.Error())
	}

	// * respond success
	return s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: fmt.Sprintf("✅ Created round #%d for recurring payment '%s'", *round.Id, recurringName),
		},
	})
}
