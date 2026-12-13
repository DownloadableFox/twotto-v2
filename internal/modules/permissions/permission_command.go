package permissions

import (
	"context"
	"fmt"
	"time"

	"github.com/DownloadableFox/twotto-v2/internal/api"
	"github.com/bwmarrin/discordgo"
	"github.com/rs/zerolog"
)

var _ api.Command = (*PermissionCommand)(nil)
var _ CommandWithPermissions = (*PermissionCommand)(nil)

type PermissionCommand struct {
	logger zerolog.Logger
}

func NewPermissionCommand(parent zerolog.Logger) *PermissionCommand {
	return &PermissionCommand{
		logger: parent.With().Str("command", "permission").Logger(),
	}
}

func (p *PermissionCommand) Data() discordgo.ApplicationCommand {
	return discordgo.ApplicationCommand{
		Name:        "permission",
		Description: "Manage permissions for certain roles in the server",
		Options: []*discordgo.ApplicationCommandOption{
			{
				Name:        "grant",
				Description: "Grants a permission to a role",
				Type:        discordgo.ApplicationCommandOptionSubCommand,
				Options: []*discordgo.ApplicationCommandOption{
					{
						Name:        "role",
						Description: "The role to grant the permission to",
						Type:        discordgo.ApplicationCommandOptionRole,
						Required:    true,
					},
					{
						Name:        "permission",
						Description: "The permission to be granted",
						Type:        discordgo.ApplicationCommandOptionString,
						Required:    true,
					},
				},
			},
			{
				Name:        "revoke",
				Description: "Revokes a permission to a role",
				Type:        discordgo.ApplicationCommandOptionSubCommand,
				Options: []*discordgo.ApplicationCommandOption{
					{
						Name:        "role",
						Description: "The role to revoke the permission to",
						Type:        discordgo.ApplicationCommandOptionRole,
						Required:    true,
					},
					{
						Name:        "permission",
						Description: "The permission to be revoked",
						Type:        discordgo.ApplicationCommandOptionString,
						Required:    true,
					},
				},
			},
			{
				Name:        "list",
				Description: "List all the permissions a role has",
				Type:        discordgo.ApplicationCommandOptionSubCommand,
				Options: []*discordgo.ApplicationCommandOption{
					{
						Name:        "role",
						Description: "The role to list permissions for",
						Type:        discordgo.ApplicationCommandOptionRole,
						Required:    true,
					},
				},
			},
		},
	}
}

func (p *PermissionCommand) Execute(c context.Context, s *discordgo.Session, i *discordgo.InteractionCreate) error {
	response := &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Flags: discordgo.MessageFlagsEphemeral,
			Embeds: []*discordgo.MessageEmbed{
				{
					Title:       "Pong! :3",
					Color:       api.ColorInfo,
					Description: fmt.Sprintf("I am alive and well! Server time is <t:%d:f>.", time.Now().Unix()),
				},
			},
		},
	}

	if err := s.InteractionRespond(i.Interaction, response); err != nil {
		return err
	}

	return nil
}

func (p *PermissionCommand) PermissionRequired() []string {
	return []string{"permissions.manage"}
}
