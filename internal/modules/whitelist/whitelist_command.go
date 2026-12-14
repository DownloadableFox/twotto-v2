package whitelist

import (
	"context"
	"fmt"
	"strings"

	"github.com/DownloadableFox/twotto-v2/internal/api"
	"github.com/DownloadableFox/twotto-v2/internal/modules/permissions"
	"github.com/bwmarrin/discordgo"
	"github.com/rs/zerolog"
)

var _ api.Command = (*WhitelistCommand)(nil)
var _ permissions.CommandWithPermissions = (*WhitelistCommand)(nil)

type WhitelistCommand struct {
	logger  zerolog.Logger
	service *Service
}

func NewWhitelistCommand(service *Service, parent zerolog.Logger) *WhitelistCommand {
	return &WhitelistCommand{
		logger:  parent.With().Str("command", "whitelist").Logger(),
		service: service,
	}
}

func (w *WhitelistCommand) Data() discordgo.ApplicationCommand {
	return discordgo.ApplicationCommand{
		Name:        "whitelist",
		Description: "Manage the whitelist for the bot.",
		Options: []*discordgo.ApplicationCommandOption{
			{
				Name:        "add",
				Description: "Add a user to the whitelist.",
				Type:        discordgo.ApplicationCommandOptionSubCommand,
				Options: []*discordgo.ApplicationCommandOption{
					{
						Name:        "user",
						Description: "The user to add to the whitelist.",
						Type:        discordgo.ApplicationCommandOptionUser,
						Required:    true,
					},
				},
			},
			{
				Name:        "remove",
				Description: "Remove a user from the whitelist.",
				Type:        discordgo.ApplicationCommandOptionSubCommand,
				Options: []*discordgo.ApplicationCommandOption{
					{
						Name:        "user",
						Description: "The user to remove from the whitelist.",
						Type:        discordgo.ApplicationCommandOptionUser,
						Required:    true,
					},
				},
			},
			{
				Name:        "list",
				Description: "List all users on the whitelist.",
				Type:        discordgo.ApplicationCommandOptionSubCommand,
			},
			{
				Name:        "clear",
				Description: "Clear the entire whitelist for this guild.",
				Type:        discordgo.ApplicationCommandOptionSubCommand,
			},
			{
				Name:        "add-all",
				Description: "Add all users in the guild to the whitelist.",
				Type:        discordgo.ApplicationCommandOptionSubCommand,
			},
			{
				Name:        "config",
				Description: "Configure the whitelist settings.",
				Type:        discordgo.ApplicationCommandOptionSubCommandGroup,
				Options: []*discordgo.ApplicationCommandOption{
					{
						Name:        "enable",
						Description: "Enable the whitelist.",
						Type:        discordgo.ApplicationCommandOptionSubCommand,
					},
					{
						Name:        "disable",
						Description: "Disable the whitelist.",
						Type:        discordgo.ApplicationCommandOptionSubCommand,
					},
					{
						Name:        "status",
						Description: "Check the current status of the whitelist.",
						Type:        discordgo.ApplicationCommandOptionSubCommand,
					},
					{
						Name:        "set-default-role",
						Description: "Set the role automatically assigned to whitelisted new joiners.",
						Type:        discordgo.ApplicationCommandOptionSubCommand,
						Options: []*discordgo.ApplicationCommandOption{
							{
								Name:        "role",
								Description: "The role to set as default.",
								Type:        discordgo.ApplicationCommandOptionRole,
								Required:    true,
							},
						},
					},
					{
						Name:        "clear-default-role",
						Description: "Clear the default role assignment.",
						Type:        discordgo.ApplicationCommandOptionSubCommand,
					},
					{
						Name:        "set-remove-on-ban",
						Description: "Control whether whitelisted users are removed when banned.",
						Type:        discordgo.ApplicationCommandOptionSubCommand,
						Options: []*discordgo.ApplicationCommandOption{
							{
								Name:        "enabled",
								Description: "Whether to remove users from the whitelist when banned.",
								Type:        discordgo.ApplicationCommandOptionBoolean,
								Required:    true,
							},
						},
					},
				},
			},
		},
	}
}

func (*WhitelistCommand) PermissionRequired() []string {
	return []string{"whitelist.command"}
}

func (w *WhitelistCommand) Execute(c context.Context, s *discordgo.Session, i *discordgo.InteractionCreate) error {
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
	case "add":
		return w.handleAdd(c, s, i, data.Options[0].Options)
	case "remove":
		return w.handleRemove(c, s, i, data.Options[0].Options)
	case "list":
		return w.handleList(c, s, i)
	case "clear":
		return w.handleClear(c, s, i)
	case "add-all":
		return w.handleAddAll(c, s, i)
	case "config":
		return w.handleConfig(c, s, i, data.Options[0].Options)
	default:
		return fmt.Errorf("unknown subcommand: %s", data.Options[0].Name)
	}
}

func (w *WhitelistCommand) handleAdd(c context.Context, s *discordgo.Session, i *discordgo.InteractionCreate, options []*discordgo.ApplicationCommandInteractionDataOption) error {
	guildID := i.GuildID

	userID, err := api.GetUserOption(i, options, "user")
	if err != nil {
		return editEmbed(i, s, &discordgo.MessageEmbed{
			Title:       "Failed to add user :(",
			Color:       api.ColorError,
			Description: "Could not find the specified user option.",
		})
	}

	err = w.service.Add(c, guildID, userID)
	if err == nil {
		return editEmbed(i, s, &discordgo.MessageEmbed{
			Title:       "User whitelisted!",
			Color:       api.ColorSuccess,
			Description: fmt.Sprintf("%s has been added to the whitelist.", formatMention(userID)),
		})
	}

	w.logger.Error().Err(err).Msgf("[Whitelist] Failed to add user %s to whitelist", userID)

	return editEmbed(i, s, &discordgo.MessageEmbed{
		Title:       "Failed to add user :(",
		Color:       api.ColorError,
		Description: "An unexpected error occurred while adding the user to the whitelist.",
	})
}

func (w *WhitelistCommand) handleRemove(c context.Context, s *discordgo.Session, i *discordgo.InteractionCreate, options []*discordgo.ApplicationCommandInteractionDataOption) error {
	guildID := i.GuildID

	userID, err := api.GetUserOption(i, options, "user")
	if err != nil {
		return editEmbed(i, s, &discordgo.MessageEmbed{
			Title:       "Failed to remove user :(",
			Color:       api.ColorError,
			Description: "Could not find the specified user option.",
		})
	}

	err = w.service.Remove(c, guildID, userID)
	if err == nil {
		return editEmbed(i, s, &discordgo.MessageEmbed{
			Title:       "User removed from whitelist!",
			Color:       api.ColorResult,
			Description: fmt.Sprintf("%s has been removed from the whitelist.", formatMention(userID)),
		})
	}

	w.logger.Error().Err(err).Msgf("[Whitelist] Failed to remove user %s from whitelist", userID)

	return editEmbed(i, s, &discordgo.MessageEmbed{
		Title:       "Failed to remove user :(",
		Color:       api.ColorError,
		Description: "An unexpected error occurred while removing the user from the whitelist.",
	})
}

func (w *WhitelistCommand) handleList(c context.Context, s *discordgo.Session, i *discordgo.InteractionCreate) error {
	guildID := i.GuildID

	users, err := w.service.List(c, guildID)
	if err != nil {
		return editEmbed(i, s, &discordgo.MessageEmbed{
			Title:       "Failed to list whitelist :(",
			Color:       api.ColorError,
			Description: "An unexpected error occurred while listing the whitelist.",
		})
	}

	var mentionNames []string
	for _, uid := range users {
		mentionNames = append(mentionNames, formatMention(uid))
	}

	title := fmt.Sprintf("Whitelist (%d users)", len(users))
	description := ""
	if len(mentionNames) == 0 {
		description = "No users are currently whitelisted."
	} else {
		// Discord embed descriptions have a 4096 char limit; truncate if needed
		description = strings.Join(mentionNames, "\n")
	}

	return editEmbed(i, s, &discordgo.MessageEmbed{
		Title:       title,
		Color:       api.ColorInfo,
		Description: description,
	})
}

func (w *WhitelistCommand) handleClear(c context.Context, s *discordgo.Session, i *discordgo.InteractionCreate) error {
	guildID := i.GuildID

	err := w.service.Clear(c, guildID)
	if err == nil {
		return editEmbed(i, s, &discordgo.MessageEmbed{
			Title:       "Whitelist cleared!",
			Color:       api.ColorWarning,
			Description: "The whitelist has been cleared for this guild.",
		})
	}

	w.logger.Error().Err(err).Msg("[Whitelist] Failed to clear whitelist")

	return editEmbed(i, s, &discordgo.MessageEmbed{
		Title:       "Failed to clear whitelist :(",
		Color:       api.ColorError,
		Description: "An unexpected error occurred while clearing the whitelist.",
	})
}

func (w *WhitelistCommand) handleAddAll(c context.Context, s *discordgo.Session, i *discordgo.InteractionCreate) error {
	guildID := i.GuildID

	members, err := s.GuildMembers(guildID, "", 1000)
	if err != nil {
		return editEmbed(i, s, &discordgo.MessageEmbed{
			Title:       "Failed to fetch members :(",
			Color:       api.ColorError,
			Description: "Could not retrieve the guild's member list.",
		})
	}

	count := 0
	for _, member := range members {
		if member.User.Bot {
			continue
		}
		if err := w.service.Add(c, guildID, member.User.ID); err == nil {
			count++
		}
	}

	return editEmbed(i, s, &discordgo.MessageEmbed{
		Title:       "All users whitelisted!",
		Color:       api.ColorSuccess,
		Description: fmt.Sprintf("%d users (excluding bots) have been added to the whitelist.", count),
	})
}

func (w *WhitelistCommand) handleConfig(c context.Context, s *discordgo.Session, i *discordgo.InteractionCreate, options []*discordgo.ApplicationCommandInteractionDataOption) error {
	subOpts := options[0].Options
	switch options[0].Name {
	case "enable":
		return w.configEnable(c, s, i)
	case "disable":
		return w.configDisable(c, s, i)
	case "status":
		return w.configStatus(c, s, i)
	case "set-default-role":
		return w.configSetDefaultRole(c, s, i, subOpts)
	case "clear-default-role":
		return w.configClearDefaultRole(c, s, i)
	case "set-remove-on-ban":
		return w.configSetRemoveOnBan(c, s, i, subOpts)
	default:
		return fmt.Errorf("unknown config subcommand: %s", options[0].Name)
	}
}

func (w *WhitelistCommand) configEnable(c context.Context, s *discordgo.Session, i *discordgo.InteractionCreate) error {
	if err := w.service.Enable(c, i.GuildID); err != nil {
		return editEmbed(i, s, &discordgo.MessageEmbed{
			Title:       "Failed to enable whitelist :(",
			Color:       api.ColorError,
			Description: "An unexpected error occurred.",
		})
	}

	return editEmbed(i, s, &discordgo.MessageEmbed{
		Title:       "Whitelist enabled!",
		Color:       api.ColorSuccess,
		Description: "The whitelist is now enabled. Non-whitelisted users will be kicked on join.",
	})
}

func (w *WhitelistCommand) configDisable(c context.Context, s *discordgo.Session, i *discordgo.InteractionCreate) error {
	if err := w.service.Disable(c, i.GuildID); err != nil {
		return editEmbed(i, s, &discordgo.MessageEmbed{
			Title:       "Failed to disable whitelist :(",
			Color:       api.ColorError,
			Description: "An unexpected error occurred.",
		})
	}

	return editEmbed(i, s, &discordgo.MessageEmbed{
		Title:       "Whitelist disabled!",
		Color:       api.ColorWarning,
		Description: "The whitelist is now disabled.",
	})
}

func (w *WhitelistCommand) configStatus(c context.Context, s *discordgo.Session, i *discordgo.InteractionCreate) error {
	enabled := w.service.IsEnabled(c, i.GuildID)
	status := map[bool]string{true: "enabled", false: "disabled"}[enabled]

	return editEmbed(i, s, &discordgo.MessageEmbed{
		Title:       "Whitelist status",
		Color:       api.ColorInfo,
		Description: fmt.Sprintf("The whitelist is currently **%s**.", status),
	})
}

func (w *WhitelistCommand) configSetDefaultRole(c context.Context, s *discordgo.Session, i *discordgo.InteractionCreate, options []*discordgo.ApplicationCommandInteractionDataOption) error {
	roleID, err := api.GetRoleOption(i, options, "role")
	if err != nil {
		return editEmbed(i, s, &discordgo.MessageEmbed{
			Title:       "Failed to set default role :(",
			Color:       api.ColorError,
			Description: "Could not find the specified role option.",
		})
	}

	if err := w.service.SetDefaultRole(c, i.GuildID, roleID); err != nil {
		return editEmbed(i, s, &discordgo.MessageEmbed{
			Title:       "Failed to set default role :(",
			Color:       api.ColorError,
			Description: "An unexpected error occurred.",
		})
	}

	return editEmbed(i, s, &discordgo.MessageEmbed{
		Title:       "Default role set!",
		Color:       api.ColorSuccess,
		Description: fmt.Sprintf("Newly whitelisted joiners will receive <@&%s>.", roleID),
	})
}

func (w *WhitelistCommand) configClearDefaultRole(c context.Context, s *discordgo.Session, i *discordgo.InteractionCreate) error {
	if err := w.service.SetDefaultRole(c, i.GuildID, ""); err != nil {
		return editEmbed(i, s, &discordgo.MessageEmbed{
			Title:       "Failed to clear default role :(",
			Color:       api.ColorError,
			Description: "An unexpected error occurred.",
		})
	}

	return editEmbed(i, s, &discordgo.MessageEmbed{
		Title:       "Default role cleared!",
		Color:       api.ColorWarning,
		Description: "The default role for newly whitelisted joiners has been cleared.",
	})
}

func (w *WhitelistCommand) configSetRemoveOnBan(c context.Context, s *discordgo.Session, i *discordgo.InteractionCreate, options []*discordgo.ApplicationCommandInteractionDataOption) error {
	enabled, err := api.GetBooleanOption(options, "enabled")
	if err != nil {
		return editEmbed(i, s, &discordgo.MessageEmbed{
			Title:       "Failed to configure remove-on-ban :(",
			Color:       api.ColorError,
			Description: "Could not parse the provided value.",
		})
	}

	if err := w.service.SetRemoveOnBan(c, i.GuildID, enabled); err != nil {
		return editEmbed(i, s, &discordgo.MessageEmbed{
			Title:       "Failed to configure remove-on-ban :(",
			Color:       api.ColorError,
			Description: "An unexpected error occurred.",
		})
	}

	word := "now"
	color := api.ColorSuccess
	if !enabled {
		word = "no longer"
		color = api.ColorWarning
	}

	return editEmbed(i, s, &discordgo.MessageEmbed{
		Title:       "Remove-on-ban configured!",
		Color:       color,
		Description: fmt.Sprintf("Whitelisted users will %s be removed from the whitelist when banned.", word),
	})
}
