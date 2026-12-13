package ledger

import (
	"context"
	"fmt"

	"github.com/bwmarrin/discordgo"
	"github.com/DownloadableFox/twotto-v2/internal/api"
	"github.com/rs/zerolog"
)

// permissionAdmin is a shared pointer value so the compiler can optimise away
// repeated allocations when the command struct is serialised by discordgo.
var permissionAdmin *int64 = func() *int64 { p := int64(discordgo.PermissionAdministrator); return &p }()

var _ api.Command = (*LedgerCommand)(nil)

type LedgerCommand struct {
	logger  zerolog.Logger
	service *Service
}

func NewLedgerCommand(service *Service, parent zerolog.Logger) *LedgerCommand {
	return &LedgerCommand{
		logger:  parent.With().Str("command", "ledger").Logger(),
		service: service,
	}
}

func (c *LedgerCommand) Data() discordgo.ApplicationCommand {
	return discordgo.ApplicationCommand{
		Name:                     "ledger",
		Description:              "Manage the message ledger / logging system.",
		DefaultMemberPermissions: permissionAdmin,
		Options: []*discordgo.ApplicationCommandOption{
			commandEnable,
			commandDisable,
			commandStatus,
		},
	}
}

// ── Sub-command definitions ───────────────────────────────────

var commandEnable = &discordgo.ApplicationCommandOption{
	Name:        "enable",
	Description: "Enable message logging. Requires an existing log channel.",
	Type:        discordgo.ApplicationCommandOptionSubCommand,
	Options: []*discordgo.ApplicationCommandOption{
		{
			Name:        "channel",
			Description: "The channel to send log messages to.",
			Type:        discordgo.ApplicationCommandOptionChannel,
			Required:    true,
		},
	},
}

var commandDisable = &discordgo.ApplicationCommandOption{
	Name:        "disable",
	Description: "Disable message logging for this server.",
	Type:        discordgo.ApplicationCommandOptionSubCommand,
}

var commandStatus = &discordgo.ApplicationCommandOption{
	Name:        "status",
	Description: "Show current ledger status.",
	Type:        discordgo.ApplicationCommandOptionSubCommand,
}

// ── Execute routing ───────────────────────────────────────────

func (c *LedgerCommand) Execute(ctx context.Context, s *discordgo.Session, i *discordgo.InteractionCreate) error {
	if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{Flags: discordgo.MessageFlagsEphemeral},
	}); err != nil {
		return fmt.Errorf("defer response: %w", err)
	}

	data := i.ApplicationCommandData()
	switch data.Options[0].Name {
	case "enable":
		return c.handleEnable(s, i, data.Options[0].Options)
	case "disable":
		return c.handleDisable(s, i)
	case "status":
		return c.handleStatus(s, i)
	default:
		return fmt.Errorf("unknown subcommand: %s", data.Options[0].Name)
	}
}

// ── Command handlers ──────────────────────────────────────────

func (c *LedgerCommand) handleEnable(sess *discordgo.Session, i *discordgo.InteractionCreate, opts []*discordgo.ApplicationCommandInteractionDataOption) error {
	chID, err := getOptionChannelID(opts, "channel")
	if err != nil {
		return replyError(i, sess, "Could not resolve the channel option.")
	}

	svc := c.service
	if err := svc.SetEnabled(context.Background(), i.GuildID, true); err != nil {
		return replyError(i, sess, "Failed to enable logging.")
	}
	if err := svc.SetLogChannel(context.Background(), i.GuildID, chID); err != nil {
		return replyError(i, sess, "Failed to save log channel setting.")
	}

	return replySuccess(i, sess, "Logging enabled — messages will be sent to <#"+chID+">.")
}

func (c *LedgerCommand) handleDisable(sess *discordgo.Session, i *discordgo.InteractionCreate) error {
	svc := c.service
	if err := svc.SetEnabled(context.Background(), i.GuildID, false); err != nil {
		return replyError(i, sess, "Failed to disable logging.")
	}
	return replySuccess(i, sess, "Logging has been disabled for this server.")
}

func (c *LedgerCommand) handleStatus(sess *discordgo.Session, i *discordgo.InteractionCreate) error {
	svc := c.service
	enabled := svc.IsEnabled(context.Background(), i.GuildID)
	channel := svc.GetLogChannel(context.Background(), i.GuildID)

	statusText := map[bool]string{true: "Enabled", false: "Disabled"}[enabled]
	desc := fmt.Sprintf("**Status**: %s\n**Log Channel**: %s", statusText, mentionChannel(channel))

	title := "Ledger Status"
	color := api.ColorInfo
	if enabled {
		color = api.ColorSuccess
	}

	return replyEmbed(i, sess, &discordgo.MessageEmbed{
		Title:       title,
		Color:       color,
		Description: desc,
	})
}
