package reaction_roles

import (
	"context"
	"fmt"
	"strconv"

	"github.com/DownloadableFox/twotto-v2/internal/api"
	"github.com/DownloadableFox/twotto-v2/internal/modules/core/middlewares"
	"github.com/DownloadableFox/twotto-v2/internal/modules/permissions"
	"github.com/bwmarrin/discordgo"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

var _ api.Module = (*ReactionRoleModule)(nil)

// ReactionRoleModule wires together the repository, service, events, and command.
type ReactionRoleModule struct {
	Logger zerolog.Logger
	DB     *gorm.DB
	Client *discordgo.Session
}

func NewReactionRoleModule(parent zerolog.Logger, db *gorm.DB, client *discordgo.Session) *ReactionRoleModule {
	return &ReactionRoleModule{
		Logger: parent.With().Str("module", "reaction_roles").Logger(),
		DB:     db,
		Client: client,
	}
}

func (m *ReactionRoleModule) Events() ([]api.EventStack, error) {
	repo := NewReactionRoleRepository(m.DB)
	service := newService(m.Logger, repo, m.Client)

	events := []api.EventStack{
		api.CompileEvent(NewReactionAddEvent(m.Logger, service)),
		api.CompileEvent(NewReactionRemoveEvent(m.Logger, service)),
	}
	return events, nil
}

func (m *ReactionRoleModule) Commands() ([]api.CommandStack, error) {
	repo := NewReactionRoleRepository(m.DB)

	if err := m.DB.AutoMigrate(&ReactionRole{}); err != nil {
		return nil, fmt.Errorf("auto-migrate failed: %w", err)
	}

	service := newService(m.Logger, repo, m.Client)

	cmdMiddlewares := []api.CommandMiddleware{
		middlewares.NewRecoverMiddleware(m.Logger),
		permissions.NewPermissionMiddleware(m.Logger, permissions.NewPermissionService(permissions.NewPermissionRepository(m.DB))),
	}

	return []api.CommandStack{
		api.CompileCommand(NewSetupCommand(service, m.Logger), cmdMiddlewares...),
	}, nil
}

func (m *ReactionRoleModule) Tasks() ([]api.TaskStack, error) {
	return []api.TaskStack{}, nil
}

// ------------------------------------------------------------------
// Slash command
// ------------------------------------------------------------------

var _ api.Command = (*SetupCommand)(nil)
var _ permissions.CommandWithPermissions = (*SetupCommand)(nil)

type SetupCommand struct {
	logger  zerolog.Logger
	service *Service
}

func NewSetupCommand(service *Service, parent zerolog.Logger) *SetupCommand {
	return &SetupCommand{
		logger:  parent.With().Str("command", "reactionroles").Logger(),
		service: service,
	}
}

func (c *SetupCommand) PermissionRequired() []string {
	return []string{"reactionroles.*"}
}

func (c *SetupCommand) Data() discordgo.ApplicationCommand {
	return discordgo.ApplicationCommand{
		Name:        "reactionroles",
		Description: "Manage emoji-to-role reaction mappings.",
		Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionSubCommand,
				Name:        "add",
				Description: "Assign a role when someone reacts with an emoji.",
				Options: []*discordgo.ApplicationCommandOption{
					{Type: discordgo.ApplicationCommandOptionString, Name: "emoji", Description: "The emoji to watch (unicode char or custom emoji name).", Required: true},
					{Type: discordgo.ApplicationCommandOptionString, Name: "message_id", Description: "Discord message ID to track.", Required: true},
					{Type: discordgo.ApplicationCommandOptionString, Name: "role", Description: "The role ID to assign.", Required: true},
				},
			},
			{
				Type:        discordgo.ApplicationCommandOptionSubCommand,
				Name:        "remove",
				Description: "Remove a specific emoji→role mapping.",
				Options: []*discordgo.ApplicationCommandOption{
					{Type: discordgo.ApplicationCommandOptionInteger, Name: "id", Description: "Database record ID to remove.", Required: true},
				},
			},
			{
				Type:        discordgo.ApplicationCommandOptionSubCommand,
				Name:        "list",
				Description: "List all emoji→role mappings for this server.",
			},
			{
				Type:        discordgo.ApplicationCommandOptionSubCommand,
				Name:        "clear",
				Description: "Remove all emoji→role mappings for this server.",
			},
		},
	}
}

func (c *SetupCommand) Execute(ctx context.Context, s *discordgo.Session, i *discordgo.InteractionCreate) error {
	if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{Flags: discordgo.MessageFlagsEphemeral},
	}); err != nil {
		return err
	}

	subcmd := i.ApplicationCommandData().Options[0].Name
	switch subcmd {
	case "add":
		return c.handleAdd(s, i)
	case "remove":
		return c.handleRemove(s, i)
	case "list":
		return c.handleList(s, i)
	case "clear":
		return c.handleClear(s, i)
	default:
		return editEmbed(i, s, &discordgo.MessageEmbed{
			Title:   "Unknown subcommand :(",
			Color:   api.ColorError,
		})
	}
}

func (c *SetupCommand) handleAdd(s *discordgo.Session, i *discordgo.InteractionCreate) error {
	opts := i.ApplicationCommandData().Options[0].Options
	emoji, _ := api.GetStringOption(opts, "emoji")
	messageIDStr, _ := api.GetStringOption(opts, "message_id")
	roleID, _ := api.GetStringOption(opts, "role")

	guildID := i.GuildID

	// Validate message ID is numeric snowflake.
	if _, err := strconv.ParseUint(messageIDStr, 10, 64); err != nil {
		return editEmbed(i, s, &discordgo.MessageEmbed{
			Title:       "Invalid message ID",
			Color:       api.ColorError,
			Description: "Message ID must be a numeric value.",
		})
	}

	// Verify bot can see the target role (fails if role is invisible to bot).
	if _, err := GetRoleFromCache(s, guildID, roleID); err != nil {
		return editEmbed(i, s, &discordgo.MessageEmbed{
			Title:       "Unknown role",
			Color:       api.ColorError,
			Description: "Could not find the specified role. Make sure the bot can see it.",
		})
	}

	ctx := context.Background()

	exists, _ := c.service.ExistsForEmojiAndRole(ctx, guildID, emoji, roleID)
	if exists {
		return editEmbed(i, s, &discordgo.MessageEmbed{
			Title:       "Duplicate mapping",
			Color:       api.ColorWarning,
			Description: fmt.Sprintf("A mapping for emoji `%s` → role <@&%s> already exists.", emoji, roleID),
		})
	}

	record := &ReactionRole{GuildID: guildID, Emoji: emoji, RoleID: roleID}
	if err := c.service.repo.Create(ctx, record); err != nil {
		c.logger.Error().Err(err).Msg("[reaction_roles] Failed to create mapping")
		return editEmbed(i, s, &discordgo.MessageEmbed{
			Title:       "Failed to add mapping",
			Color:       api.ColorError,
			Description: "An unexpected database error occurred.",
		})
	}

	return editEmbed(i, s, &discordgo.MessageEmbed{
		Title:       "Reaction role added!",
		Color:       api.ColorSuccess,
		Description: fmt.Sprintf("Users who react with **%s** on message `%s` will receive **%s**.", emoji, messageIDStr, mentionRole(roleID)),
	})
}

func (c *SetupCommand) handleRemove(s *discordgo.Session, i *discordgo.InteractionCreate) error {
	idVal, err := api.GetIntegerOption(i.ApplicationCommandData().Options[0].Options, "id")
	if err != nil {
		return editEmbed(i, s, &discordgo.MessageEmbed{
			Title:       "Invalid ID",
			Color:       api.ColorError,
			Description: "Please provide a valid integer ID.",
		})
	}

	ctx := context.Background()
	err = c.service.repo.DeleteByID(ctx, uint(idVal))
	if err != nil {
		return editEmbed(i, s, &discordgo.MessageEmbed{
			Title:       "Not found",
			Color:       api.ColorError,
			Description: "No mapping with that ID exists.",
		})
	}

	return editEmbed(i, s, &discordgo.MessageEmbed{
		Title:       "Mapping removed",
		Color:       api.ColorResult,
		Description: "The reaction role mapping has been removed.",
	})
}

func (c *SetupCommand) handleList(s *discordgo.Session, i *discordgo.InteractionCreate) error {
	config, err := c.service.AllByGuild(context.Background(), i.GuildID)
	if err != nil {
		c.logger.Error().Err(err).Msg("[reaction_roles] Failed to list mappings")
		return editEmbed(i, s, &discordgo.MessageEmbed{
			Title:   "Failed to list mappings",
			Color:   api.ColorError,
		})
	}

	var descriptions []string
	for _, cfg := range config {
		descriptions = append(descriptions, fmt.Sprintf("**%s** → %s *(#%d)*", cfg.Emoji, mentionRole(cfg.RoleID), cfg.ID))
	}

	title := fmt.Sprintf("Reaction Roles (%d)", len(config))
	desc := ""
	if len(descriptions) > 0 {
		desc = join(descriptions, "\n")
	} else {
		desc = "No reaction roles configured yet."
	}

	return editEmbed(i, s, &discordgo.MessageEmbed{
		Title:       title,
		Color:       api.ColorInfo,
		Description: desc,
	})
}

func (c *SetupCommand) handleClear(s *discordgo.Session, i *discordgo.InteractionCreate) error {
	if err := c.service.repo.ClearGuild(context.Background(), i.GuildID); err != nil {
		c.logger.Error().Err(err).Msg("[reaction_roles] Failed to clear mappings")
		return editEmbed(i, s, &discordgo.MessageEmbed{
			Title:       "Failed to clear",
			Color:       api.ColorError,
		})
	}

	return editEmbed(i, s, &discordgo.MessageEmbed{
		Title:       "All mappings cleared",
		Color:       api.ColorWarning,
		Description: "All emoji-to-role mappings for this server have been deleted.",
	})
}
