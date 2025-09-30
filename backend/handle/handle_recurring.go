package handle

import (
	"backend/generate/psql"
	"context"
	"fmt"
	"strconv"

	"github.com/bwmarrin/discordgo"
)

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
	case "list":
		return r.handleRecurringList(s, i, subcommand.Options)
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
	_, er = r.recurring.RecurringCreate(context.Background(), *biller.Id, *server.Id, name, amount)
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
		er = r.recurring.RecipientAdd(context.Background(), *recurring.Id, *recipient.Id, amount)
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
		er = r.recurring.RecipientRemove(context.Background(), *recurring.Id, *recipient.Id)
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

	// * send processing response to prevent timeout
	err = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
	})
	if err != nil {
		return err
	}

	// * create round and process payments
	result, er := r.recurring.RecurringSnap(context.Background(), *recurring.Id)
	if er != nil {
		errorMsg := fmt.Sprintf("❌ Failed to create recurring snap: %s", er.Error())
		_, err = s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{
			Content: &errorMsg,
		})
		return err
	}

	// * build rich embed message
	embed := &discordgo.MessageEmbed{
		Title: fmt.Sprintf("✅ Recurring Payment Snap Created: %s", result.RecurringName),
		Color: 0x00ff00, // Green color
		Footer: &discordgo.MessageEmbedFooter{
			Text:    fmt.Sprintf("Created by %s", i.Member.User.Username),
			IconURL: i.Member.User.AvatarURL(""),
		},
	}

	// * round information
	roundInfo := fmt.Sprintf("**Round ID:** #%d\n", result.RoundId)
	roundInfo += fmt.Sprintf("**Total Amount:** %.2f THB\n", result.TotalAmount)
	roundInfo += fmt.Sprintf("**Recipients:** %d people\n", result.RecipientCount)
	roundInfo += fmt.Sprintf("**Remaining Balance:** %.2f THB", result.RemainingBalance)

	embed.Fields = append(embed.Fields, &discordgo.MessageEmbedField{
		Name:   "📊 Round Summary",
		Value:  roundInfo,
		Inline: false,
	})

	// * payment processing details
	if len(result.ProcessedPayments) > 0 {
		var paymentDetails string
		for i, payment := range result.ProcessedPayments {
			if i >= 10 {
				paymentDetails += fmt.Sprintf("... and %d more recipients", len(result.ProcessedPayments)-10)
				break
			}

			statusEmoji := "❌"
			switch payment.Status {
			case "paid":
				statusEmoji = "✅"
			case "can_be_paid":
				statusEmoji = "💰"
			case "partial_payment_available":
				statusEmoji = "⚠️"
			}

			paymentDetails += fmt.Sprintf("%s **%s**: %.2f THB", statusEmoji, payment.RecipientName, payment.Amount)
			if payment.PaidAmount > 0 && payment.Status != "paid" {
				paymentDetails += fmt.Sprintf(" (%.2f THB available)", payment.PaidAmount)
			}
			paymentDetails += "\n"
		}

		embed.Fields = append(embed.Fields, &discordgo.MessageEmbedField{
			Name:   "👥 Recipient Payment Status",
			Value:  paymentDetails,
			Inline: false,
		})
	}

	// * recent transactions if available
	if len(result.RecentTransactions) > 0 {
		var transactionText string
		for i, tx := range result.RecentTransactions {
			if i >= 5 {
				break
			}
			transactionText += fmt.Sprintf("%.2f THB - %s (%s)\n",
				tx.Amount, tx.ReferenceNo, tx.CreatedAt.Format("01/02 15:04"))
		}

		embed.Fields = append(embed.Fields, &discordgo.MessageEmbedField{
			Name:   "💳 Recent Payments",
			Value:  transactionText,
			Inline: false,
		})
	}

	// * respond with rich embed
	_, err = s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{
		Embeds: &[]*discordgo.MessageEmbed{embed},
	})
	return err
}

func (r *Handler) handleRecurringList(s *discordgo.Session, i *discordgo.InteractionCreate, options []*discordgo.ApplicationCommandInteractionDataOption) error {
	// * get server
	server, err := r.database.P().ServerGetByDiscordIden(context.Background(), &i.GuildID)
	if err != nil {
		return r.respondError(s, i, "failed to get server")
	}

	// * send processing response to prevent timeout
	err = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
	})
	if err != nil {
		return err
	}

	// * get all recurring payments in server
	recurrings, err := r.database.P().RecurringListByServer(context.Background(), server.Id)
	if err != nil {
		errorMsg := fmt.Sprintf("❌ Failed to get recurring payments: %s", err.Error())
		_, err = s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{
			Content: &errorMsg,
		})
		return err
	}

	// * build rich embed message
	embed := &discordgo.MessageEmbed{
		Title: fmt.Sprintf("📋 All Recurring Payments in Server"),
		Color: 0x0099ff, // Blue color
		Footer: &discordgo.MessageEmbedFooter{
			Text:    fmt.Sprintf("Requested by %s", i.Member.User.Username),
			IconURL: i.Member.User.AvatarURL(""),
		},
	}

	if len(recurrings) == 0 {
		embed.Description = "No recurring payments found in this server."
		_, err = s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{
			Embeds: &[]*discordgo.MessageEmbed{embed},
		})
		return err
	}

	// * group recurring payments by biller
	billerMap := make(map[string][]psql.RecurringListByServerRow)
	for _, recurring := range recurrings {
		billerName := *recurring.User.BillerName
		billerMap[billerName] = append(billerMap[billerName], recurring)
	}

	// * create fields for each biller
	for billerName, userRecurrings := range billerMap {
		var fieldValue string
		for _, recurring := range userRecurrings {
			amount, _ := strconv.ParseFloat(*recurring.Recurring.Amount, 64)
			fieldValue += fmt.Sprintf("**%s** - %.2f THB\n", *recurring.Recurring.Name, amount)
			fieldValue += fmt.Sprintf("└─ %d active recipients\n", *recurring.ActiveRecipientCount)
			fieldValue += fmt.Sprintf("└─ Created: %s\n\n", recurring.Recurring.CreatedAt.Format("2006-01-02"))
		}

		embed.Fields = append(embed.Fields, &discordgo.MessageEmbedField{
			Name:   fmt.Sprintf("💰 %s's Recurring Payments", billerName),
			Value:  fieldValue,
			Inline: false,
		})
	}

	// * add summary field
	totalRecurrings := len(recurrings)
	totalBillers := len(billerMap)
	var totalAmount float64
	for _, recurring := range recurrings {
		amount, _ := strconv.ParseFloat(*recurring.Recurring.Amount, 64)
		totalAmount += amount
	}

	summaryValue := fmt.Sprintf("**Total Recurring Payments:** %d\n", totalRecurrings)
	summaryValue += fmt.Sprintf("**Total Billers:** %d\n", totalBillers)
	summaryValue += fmt.Sprintf("**Total Amount:** %.2f THB", totalAmount)

	embed.Fields = append(embed.Fields, &discordgo.MessageEmbedField{
		Name:   "📊 Summary",
		Value:  summaryValue,
		Inline: false,
	})

	// * respond with rich embed
	_, err = s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{
		Embeds: &[]*discordgo.MessageEmbed{embed},
	})
	return err
}
