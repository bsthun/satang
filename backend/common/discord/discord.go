package discord

import (
	"backend/common/config"
	"backend/generate/psql"
	"backend/type/common"
	"context"
	"fmt"
	"log"

	"github.com/bwmarrin/discordgo"
	"github.com/openai/openai-go"
	"go.uber.org/fx"
)

type Discord struct {
	session  *discordgo.Session
	config   *config.Config
	database common.Database
	openai   *openai.Client
	handlers map[string]Handler
}

type Handler interface {
	Handle(s *discordgo.Session, i *discordgo.InteractionCreate) error
}

func Init(
	lc fx.Lifecycle,
	config *config.Config,
	database common.Database,
	openai *openai.Client,
) *Discord {
	// * create discord session
	session, err := discordgo.New("Bot " + config.DiscordToken)
	if err != nil {
		log.Fatalf("failed to create discord session: %v", err)
	}

	discord := &Discord{
		session:  session,
		config:   config,
		database: database,
		openai:   openai,
		handlers: make(map[string]Handler),
	}

	// * register interaction handler
	session.AddHandler(discord.handleInteraction)

	// * register guild joined handler
	session.AddHandler(discord.handleGuildCreate)

	lc.Append(fx.Hook{
		OnStart: func(context.Context) error {
			// * open discord connection
			if err := session.Open(); err != nil {
				return fmt.Errorf("failed to open discord connection: %v", err)
			}

			// * register slash commands
			if err := discord.registerCommands(); err != nil {
				return fmt.Errorf("failed to register commands: %v", err)
			}

			log.Println("Discord bot started successfully")
			return nil
		},
		OnStop: func(context.Context) error {
			return session.Close()
		},
	})

	return discord
}

func (r *Discord) RegisterHandler(command string, handler Handler) {
	r.handlers[command] = handler
}

func (r *Discord) handleInteraction(s *discordgo.Session, i *discordgo.InteractionCreate) {
	if i.Type != discordgo.InteractionApplicationCommand {
		return
	}

	data := i.ApplicationCommandData()

	// * handle main command
	if data.Name != "satang" {
		return
	}

	// * get subcommand
	if len(data.Options) == 0 {
		return
	}

	subcommand := data.Options[0].Name
	handler, ok := r.handlers[subcommand]
	if !ok {
		_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "Unknown command: " + subcommand,
				Flags:   discordgo.MessageFlagsEphemeral,
			},
		})
		return
	}

	// * execute handler
	if err := handler.Handle(s, i); err != nil {
		_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: fmt.Sprintf("Error: %v", err),
				Flags:   discordgo.MessageFlagsEphemeral,
			},
		})
	}
}

func (r *Discord) handleGuildCreate(s *discordgo.Session, g *discordgo.GuildCreate) {
	// * construct context
	ctx := context.TODO()

	// * check if server already exists
	server, _ := r.database.P().ServerGetByDiscordIden(ctx, &g.ID)
	if server.Id != nil {
		return
	}

	// * create new server
	iconUrl := g.IconURL("256")
	createdServer, err := r.database.P().ServerCreate(ctx, &psql.ServerCreateParams{
		DiscordIden: &g.ID,
		Name:        &g.Name,
		IconUrl:     &iconUrl,
		OwnerId:     &g.OwnerID,
		Config:      []byte("{}"),
	})
	if err != nil {
		log.Printf("failed to create server: %v", err)
		return
	}

	// * create channels
	for _, channel := range g.Channels {
		channelTypeStr := fmt.Sprintf("%d", channel.Type)
		_, _ = r.database.P().ChannelCreate(ctx, &psql.ChannelCreateParams{
			ServerId:    createdServer.Id,
			DiscordIden: &channel.ID,
			Name:        &channel.Name,
			ChannelType: &channelTypeStr,
			Config:      []byte("{}"),
		})
	}
}

func (r *Discord) registerCommands() error {
	commands := []*discordgo.ApplicationCommand{
		{
			Name:        "satang",
			Description: "Recurring payment reminder bot",
			Options: []*discordgo.ApplicationCommandOption{
				{
					Name:        "register",
					Description: "Register your biller name",
					Type:        discordgo.ApplicationCommandOptionSubCommand,
					Options: []*discordgo.ApplicationCommandOption{
						{
							Type:        discordgo.ApplicationCommandOptionString,
							Name:        "biller_name",
							Description: "Your biller name for payments",
							Required:    true,
						},
					},
				},
				// * recurring group
				{
					Name:        "recurring",
					Description: "Manage recurring payments",
					Type:        discordgo.ApplicationCommandOptionSubCommandGroup,
					Options: []*discordgo.ApplicationCommandOption{
						{
							Name:        "create",
							Description: "Create a new recurring payment",
							Type:        discordgo.ApplicationCommandOptionSubCommand,
							Options: []*discordgo.ApplicationCommandOption{
								{
									Type:        discordgo.ApplicationCommandOptionString,
									Name:        "name",
									Description: "Name of the recurring payment",
									Required:    true,
								},
								{
									Type:        discordgo.ApplicationCommandOptionNumber,
									Name:        "amount",
									Description: "Amount per person",
									Required:    true,
								},
							},
						},
						{
							Name:        "recipient",
							Description: "Manage recipients",
							Type:        discordgo.ApplicationCommandOptionSubCommand,
							Options: []*discordgo.ApplicationCommandOption{
								{
									Type:        discordgo.ApplicationCommandOptionString,
									Name:        "action",
									Description: "Add or remove recipient",
									Required:    true,
									Choices: []*discordgo.ApplicationCommandOptionChoice{
										{Name: "add", Value: "add"},
										{Name: "del", Value: "del"},
									},
								},
								{
									Type:        discordgo.ApplicationCommandOptionString,
									Name:        "recurring_name",
									Description: "Name of the recurring payment",
									Required:    true,
								},
								{
									Type:        discordgo.ApplicationCommandOptionUser,
									Name:        "user",
									Description: "User to add/remove",
									Required:    true,
								},
							},
						},
						{
							Name:        "snap",
							Description: "Create a new round for recurring payment",
							Type:        discordgo.ApplicationCommandOptionSubCommand,
							Options: []*discordgo.ApplicationCommandOption{
								{
									Type:        discordgo.ApplicationCommandOptionString,
									Name:        "recurring_name",
									Description: "Name of the recurring payment",
									Required:    true,
								},
							},
						},
						{
							Name:        "list",
							Description: "List all recurring payments in the server",
							Type:        discordgo.ApplicationCommandOptionSubCommand,
						},
					},
				},
				{
					Name:        "payment",
					Description: "Record a payment with slip",
					Type:        discordgo.ApplicationCommandOptionSubCommand,
					Options: []*discordgo.ApplicationCommandOption{
						{
							Type:        discordgo.ApplicationCommandOptionUser,
							Name:        "biller",
							Description: "Biller user",
							Required:    true,
						},
						{
							Type:        discordgo.ApplicationCommandOptionAttachment,
							Name:        "slip",
							Description: "Payment slip image",
							Required:    true,
						},
					},
				},
			},
		},
	}

	for _, cmd := range commands {
		_, err := r.session.ApplicationCommandCreate(r.session.State.User.ID, "", cmd)
		if err != nil {
			return fmt.Errorf("failed to create command %s: %v", cmd.Name, err)
		}
	}

	return nil
}

func (r *Discord) GetDatabase() common.Database {
	return r.database
}

func (r *Discord) GetOpenAI() *openai.Client {
	return r.openai
}
