package handle

import (
	"context"
	"fmt"

	"github.com/bwmarrin/discordgo"
)

// HandlePayment processes payment slip uploads between users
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

	// * process payment
	er = r.payment.ProcessPayment(context.Background(), *payer.Id, *biller.Id, slipUrl)
	if er != nil {
		return r.respondError(s, i, er.Error())
	}

	// * respond success
	return s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: fmt.Sprintf("✅ Payment processed successfully for %s", billerUser.Username),
		},
	})
}
