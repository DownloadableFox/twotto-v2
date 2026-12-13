package permissions

import (
	"context"
	"fmt"
	"strings"

	"github.com/DownloadableFox/twotto-v2/internal/api"
	"github.com/bwmarrin/discordgo"
	"github.com/rs/zerolog"
)

var _ api.Command = (*PermissionCommand)(nil)
var _ CommandWithPermissions = (*PermissionCommand)(nil)

type PermissionCommand struct {
	logger  zerolog.Logger
	service *PermissionService
}

func NewPermissionCommand(service *PermissionService, parent zerolog.Logger) *PermissionCommand {
	return &PermissionCommand{
		logger:  parent.With().Str("command", "permission").Logger(),
		service: service,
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
	data := i.ApplicationCommandData()

	// Defer the response to avoid Discord API timeout
	if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Flags: discordgo.MessageFlagsEphemeral,
		},
	}); err != nil {
		return err
	}

	switch data.Options[0].Name {
	case "grant":
		return p.handleGrant(c, s, i, data.Options[0].Options)
	case "revoke":
		return p.handleRevoke(c, s, i, data.Options[0].Options)
	case "list":
		return p.handleList(c, s, i, data.Options[0].Options)
	default:
		return fmt.Errorf("unknown subcommand: %s", data.Options[0].Name)
	}
}

func (p *PermissionCommand) handleGrant(c context.Context, s *discordgo.Session, i *discordgo.InteractionCreate, options []*discordgo.ApplicationCommandInteractionDataOption) error {
	guildID := i.GuildID

	role, err := getRoleOption(s, i, options, "role")
	if err != nil {
		return editEmbed(i, s, &discordgo.MessageEmbed{
			Title:       "Failed to grant permission :(",
			Color:       api.ColorError,
			Description: "Could not find the specified role option.",
		})
	}

	permission, err := api.GetStringOption(options, "permission")
	if err != nil {
		return editEmbed(i, s, &discordgo.MessageEmbed{
			Title:       "Failed to grant permission :(",
			Color:       api.ColorError,
			Description: "Could not find the specified permission option.",
		})
	}

	err = p.service.Grant(c, guildID, role, permission)
	if err != nil {
		return editEmbed(i, s, &discordgo.MessageEmbed{
			Title:       "Failed to grant permission :(",
			Color:       api.ColorError,
			Description: fmt.Sprintf("An unexpected error occurred while granting `%s` to <@&%s>.", permission, role),
		})
	}

	return editEmbed(i, s, &discordgo.MessageEmbed{
		Title:       "Permission granted!",
		Color:       api.ColorSuccess,
		Description: fmt.Sprintf("Granted `%s` to <@&%s>.", permission, role),
	})
}

func (p *PermissionCommand) handleRevoke(c context.Context, s *discordgo.Session, i *discordgo.InteractionCreate, options []*discordgo.ApplicationCommandInteractionDataOption) error {
	guildID := i.GuildID

	role, err := getRoleOption(s, i, options, "role")
	if err != nil {
		return editEmbed(i, s, &discordgo.MessageEmbed{
			Title:       "Failed to revoke permission :(",
			Color:       api.ColorError,
			Description: "Could not find the specified role option.",
		})
	}

	permission, err := api.GetStringOption(options, "permission")
	if err != nil {
		return editEmbed(i, s, &discordgo.MessageEmbed{
			Title:       "Failed to revoke permission :(",
			Color:       api.ColorError,
			Description: "Could not find the specified permission option.",
		})
	}

	err = p.service.Revoke(c, guildID, role, permission)
	if err != nil {
		return editEmbed(i, s, &discordgo.MessageEmbed{
			Title:       "Failed to revoke permission :(",
			Color:       api.ColorError,
			Description: fmt.Sprintf("An unexpected error occurred while revoking `%s` from <@&%s>.", permission, role),
		})
	}

	return editEmbed(i, s, &discordgo.MessageEmbed{
		Title:       "Permission revoked!",
		Color:       api.ColorSuccess,
		Description: fmt.Sprintf("Revoked `%s` from <@&%s>.", permission, role),
	})
}

func (p *PermissionCommand) handleList(c context.Context, s *discordgo.Session, i *discordgo.InteractionCreate, options []*discordgo.ApplicationCommandInteractionDataOption) error {
	guildID := i.GuildID

	role, err := getRoleOption(s, i, options, "role")
	if err != nil {
		return editEmbed(i, s, &discordgo.MessageEmbed{
			Title:       "Failed to list permissions :(",
			Color:       api.ColorError,
			Description: "Could not find the specified role option.",
		})
	}

	permissions, err := p.service.List(c, guildID, role)
	if err != nil {
		return editEmbed(i, s, &discordgo.MessageEmbed{
			Title:       "Failed to list permissions :(",
			Color:       api.ColorError,
			Description: "An unexpected error occurred while listing permissions.",
		})
	}

	var permNames []string
	for _, perm := range permissions {
		permNames = append(permNames, perm.Permission)
	}

	title := fmt.Sprintf("Permissions for <@&%s>", role)
	var description string
	if len(permNames) == 0 {
		description = "This role has no custom permissions."
	} else {
		description = strings.Join(permNames, "\n")
	}

	return editEmbed(i, s, &discordgo.MessageEmbed{
		Title:       title,
		Color:       api.ColorInfo,
		Description: description,
	})
}

// getRoleOption extracts a role ID from command options by name.
func getRoleOption(s *discordgo.Session, i *discordgo.InteractionCreate, options []*discordgo.ApplicationCommandInteractionDataOption, name string) (string, error) {
	for _, option := range options {
		if option.Name == name {
			if option.Type != discordgo.ApplicationCommandOptionRole {
				return "", api.ErrOptionUnexpectedType
			}
			_ = option.RoleValue(s, i.GuildID) // validate type; discard result
			roleID := extractRoleID(option, s, i)
			if roleID == "" {
				return "", api.ErrOptionNotFound
			}
			return roleID, nil
		}
	}
	return "", api.ErrOptionNotFound
}

// extractRoleID tries multiple strategies to reliably extract a role ID.
func extractRoleID(option *discordgo.ApplicationCommandInteractionDataOption, s *discordgo.Session, i *discordgo.InteractionCreate) string {
	// Strategy 1: Direct string value
	if v, ok := option.Value.(string); ok && v != "" {
		return v
	}

	// Strategy 2: Numeric value (JSON floats for large integers)
	if v, ok := option.Value.(float64); ok {
		return fmt.Sprintf("%.0f", v)
	}

	// Strategy 3: Use Resolved map from ApplicationCommandData
	if cmdData, ok := i.Data.(*discordgo.ApplicationCommandInteractionData); ok {
		if cmdData.Resolved != nil {
			for rid := range cmdData.Resolved.Roles {
				if fmt.Sprintf("%v", option.Value) == rid {
					return rid
				}
			}
		}
	}

	// Strategy 4: Fallback to Member.Roles if they somehow reference this option
	if i.Member != nil {
		valStr := fmt.Sprintf("%v", option.Value)
		for _, rid := range i.Member.Roles {
			if valStr == rid {
				return rid
			}
		}
	}

	return ""
}

// editEmbed edits the pending deferred interaction response with an embed.
func editEmbed(i *discordgo.InteractionCreate, s *discordgo.Session, embed *discordgo.MessageEmbed) error {
	_, err := s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{
		Embeds: &[]*discordgo.MessageEmbed{embed},
	})
	return err
}

func (p *PermissionCommand) PermissionRequired() []string {
	return []string{"permissions.manage"}
}
