package autokick

import (
	"context"
	"fmt"
	"time"

	"github.com/DownloadableFox/twotto-v2/internal/api"
	akperms "github.com/DownloadableFox/twotto-v2/internal/modules/permissions"
	"github.com/bwmarrin/discordgo"
	"github.com/rs/zerolog"
)

var _ api.Command = (*AutokickCommand)(nil)
var _ akperms.CommandWithPermissions = (*AutokickCommand)(nil)

type AutokickCommand struct {
	service         *Service
	logger          zerolog.Logger
	durationDefault time.Duration
}

func NewAutokickCommand(service *Service, parent zerolog.Logger, durationDefault time.Duration) *AutokickCommand {
	return &AutokickCommand{
		service:         service,
		logger:          parent.With().Str("command", "autokick").Logger(),
		durationDefault: durationDefault,
	}
}

func (c *AutokickCommand) Data() discordgo.ApplicationCommand {
	var DMPermission bool = false

	return discordgo.ApplicationCommand{
		Name:         "autokick",
		Description:  "Voice-chat timeout management.",
		DMPermission: &DMPermission,
		Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionSubCommand,
				Name:        "schedule",
				Description: "Schedule a voice chat kick for yourself.",
				Options: []*discordgo.ApplicationCommandOption{
					{
						Type:        discordgo.ApplicationCommandOptionString,
						Name:        "duration",
						Description: fmt.Sprintf("Time until kick (e.g. \"10m\", \"1h30m\"). Defaults to %s.", c.durationDefault),
						Required:    false,
					},
				},
			},
			{
				Type:        discordgo.ApplicationCommandOptionSubCommand,
				Name:        "cancel",
				Description: "Cancel your scheduled voice chat kick.",
			},
		},
	}
}

// PermissionRequired returns nil so anyone can schedule/cancel their own kick.
func (c *AutokickCommand) PermissionRequired() []string {
	return nil
}

func (c *AutokickCommand) Execute(ctx context.Context, s *discordgo.Session, i *discordgo.InteractionCreate) error {
	data := i.ApplicationCommandData()

	if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{Flags: discordgo.MessageFlagsEphemeral},
	}); err != nil {
		return fmt.Errorf("defer response: %w", err)
	}

	subCmd := data.Options[0].Name
	switch subCmd {
	case "schedule":
		return c.handleSchedule(s, i, data.Options[0].Options)
	case "cancel":
		return c.handleCancel(s, i)
	default:
		return fmt.Errorf("unknown subcommand: %s", subCmd)
	}
}

func (c *AutokickCommand) handleSchedule(s *discordgo.Session, i *discordgo.InteractionCreate, opts []*discordgo.ApplicationCommandInteractionDataOption) error {
	durationStr := api.GetStringDefaultOption(opts, "duration", "")

	duration, err := parseDuration(durationStr, c.durationDefault)
	if err != nil {
		return replyError(i, s, fmt.Sprintf("Invalid duration: %v", err))
	}

	guildID := i.GuildID
	userID := i.User.ID

	// Get current voice channel from state.
	vcState, err := s.State.VoiceState(guildID, userID)
	if err != nil || vcState == nil || vcState.ChannelID == "" {
		return replyError(i, s, "You need to be in a voice channel to schedule a kick.")
	}

	c.service.ScheduleKick(guildID, userID, vcState.ChannelID, duration)

	return replySuccess(i, s, "Kick scheduled! You'll be disconnected from voice after "+duration.String()+".")
}

func (c *AutokickCommand) handleCancel(s *discordgo.Session, i *discordgo.InteractionCreate) error {
	guildID := i.GuildID
	userID := i.User.ID

	if !c.service.CancelKick(guildID, userID) {
		return replyEmbed(i, s, &discordgo.MessageEmbed{
			Title:       "No pending kick",
			Description: "There's no scheduled kick for you.",
			Color:       api.ColorInfo,
		})
	}

	return replySuccess(i, s, "Cancelled your scheduled voice chat kick.")
}
