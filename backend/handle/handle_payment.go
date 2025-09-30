package handle

import (
	"context"
	"fmt"

	"github.com/bwmarrin/discordgo"
)

func (r *Handler) HandlePayment(s *discordgo.Session, i *discordgo.InteractionCreate) error {
	// * extract options
	options := i.ApplicationCommandData().Options[0].Options
	var billerUser *discordgo.User
	var attachmentId string

	for _, opt := range options {
		switch opt.Name {
		case "biller":
			billerUser = opt.UserValue(s)
		case "slip":
			attachmentId = opt.Value.(string)
		}
	}

	// * get attachment URL
	var slipUrl string
	for _, attachment := range i.ApplicationCommandData().Resolved.Attachments {
		if attachment.ID == attachmentId {
			slipUrl = attachment.URL
			break
		}
	}

	if slipUrl == "" {
		return r.respondError(s, i, "failed to get attachment")
	}

	// * get payer user
	payer, er := r.user.GetUser(context.Background(), i.Member.User.ID)
	if er != nil {
		return r.respondError(s, i, er.Error())
	}

	// * get biller user
	biller, er := r.user.GetUser(context.Background(), billerUser.ID)
	if er != nil {
		return r.respondError(s, i, "biller not registered")
	}

	// * send processing response to prevent timeout
	err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
	})
	if err != nil {
		return err
	}

	// * process payment with enhanced response
	result, er := r.payment.ProcessPayment(context.Background(), *payer.Id, *biller.Id, slipUrl)
	if er != nil {
		errorMsg := fmt.Sprintf("❌ Payment processing failed: %s", er.Error())
		_, err = s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{
			Content: &errorMsg,
		})
		return err
	}

	// * build rich embed message
	embed := &discordgo.MessageEmbed{
		Title:  fmt.Sprintf("✅ Payment Processed Successfully for %s", billerUser.Username),
		Color:  0x00ff00, // Green color
		Fields: []*discordgo.MessageEmbedField{},
		Footer: &discordgo.MessageEmbedFooter{
			Text:    fmt.Sprintf("Processed by %s", i.Member.User.Username),
			IconURL: i.Member.User.AvatarURL(""),
		},
	}

	// * set timestamp if available
	if result.PaymentDetected != nil && result.PaymentDetected.Timestamp != nil {
		embed.Timestamp = result.PaymentDetected.Timestamp.Format("2006-01-02T15:04:05Z")
	}

	// * payment detected info
	if result.PaymentDetected != nil {
		var paymentInfo string
		paymentInfo += fmt.Sprintf("**Amount:** %.2f THB\n", result.PaymentDetected.Amount)
		paymentInfo += fmt.Sprintf("**Reference:** %s\n", result.PaymentDetected.ReferenceNo)
		paymentInfo += fmt.Sprintf("**Recipient:** %s\n", result.PaymentDetected.RecipientName)
		if result.PaymentDetected.Timestamp != nil {
			paymentInfo += fmt.Sprintf("**Timestamp:** %s\n", result.PaymentDetected.Timestamp.Format("2006-01-02 15:04:05"))
		}
		if result.PaymentDetected.FromAccountName != nil && *result.PaymentDetected.FromAccountName != "" {
			paymentInfo += fmt.Sprintf("**From:** %s", *result.PaymentDetected.FromAccountName)
			if result.PaymentDetected.FromAccountNo != nil && *result.PaymentDetected.FromAccountNo != "" {
				paymentInfo += fmt.Sprintf(" (%s)", *result.PaymentDetected.FromAccountNo)
			}
			paymentInfo += "\n"
		}

		embed.Fields = append(embed.Fields, &discordgo.MessageEmbedField{
			Name:   "💰 Payment Detected",
			Value:  paymentInfo,
			Inline: false,
		})
	}

	// * total payments and remaining balance
	var statsInfo string
	if result.TotalPayments != nil {
		statsInfo += fmt.Sprintf("**Total to %s:** %d payments (%.2f THB)\n", billerUser.Username, result.TotalPayments.Count, result.TotalPayments.Amount)
	}
	statsInfo += fmt.Sprintf("**Remaining Balance:** %.2f THB", result.RemainingBalance)

	embed.Fields = append(embed.Fields, &discordgo.MessageEmbedField{
		Name:   "📊 Payment Statistics",
		Value:  statsInfo,
		Inline: false,
	})

	// * recent payment usages with enhanced details
	if len(result.RecentTransactions) > 0 {
		var usagesText string
		var justProcessedCount int

		for i, tx := range result.RecentTransactions {
			if i >= 10 {
				break
			}

			statusEmoji := "💰"
			statusText := ""

			if tx.IsJustDone {
				statusEmoji = "✨"
				statusText = " **[JUST PROCESSED]**"
				justProcessedCount++
			}

			efficiencyPercentage := 0.0
			if tx.Amount > 0 {
				efficiencyPercentage = (tx.UsageAmount / tx.Amount) * 100
			}

			if tx.UsageAmount > 0 {
				usagesText += fmt.Sprintf("%s %.2f THB used from %.2f THB payment (%.1f%% efficiency)\n",
					statusEmoji, tx.UsageAmount, tx.Amount, efficiencyPercentage)
				usagesText += fmt.Sprintf("   📋 %s (%s)%s\n",
					tx.ReferenceNo, tx.CreatedAt.Format("01/02 15:04"), statusText)
			} else {
				usagesText += fmt.Sprintf("%s %.2f THB payment - unused balance\n",
					statusEmoji, tx.Amount)
				usagesText += fmt.Sprintf("   📋 %s (%s)%s\n",
					tx.ReferenceNo, tx.CreatedAt.Format("01/02 15:04"), statusText)
			}
		}

		fieldName := "💳 Recent Payment Usages"
		if justProcessedCount > 0 {
			fieldName += fmt.Sprintf(" (%d new)", justProcessedCount)
		}

		embed.Fields = append(embed.Fields, &discordgo.MessageEmbedField{
			Name:   fieldName,
			Value:  usagesText,
			Inline: false,
		})
	}

	// * balance utilization summary
	utilizationText := ""
	if result.RemainingBalance > 0 {
		utilizationText += fmt.Sprintf("💰 **Available for future payments:** %.2f THB\n", result.RemainingBalance)
		utilizationText += "Your payment balance is ready to automatically cover recurring payments!"
	} else {
		utilizationText += "✅ **All payments fully utilized**\n"
		utilizationText += "Add more funds to cover future recurring payments."
	}

	embed.Fields = append(embed.Fields, &discordgo.MessageEmbedField{
		Name:   "🎯 Balance Status",
		Value:  utilizationText,
		Inline: false,
	})

	// * respond success with rich embed
	_, err = s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{
		Embeds: &[]*discordgo.MessageEmbed{embed},
	})
	return err
}
