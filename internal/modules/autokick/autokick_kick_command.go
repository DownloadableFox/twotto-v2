package autokick

import (
	"context"
	"fmt"
	"time"

	"github.com/DownloadableFox/twotto-v2/internal/api"
	"github.com/bwmarrin/discordgo"
	"github.com/rs/zerolog"
)

var _ api.Command = (*KickCommand)(nil)

type KickCommand struct {
	service         *Service
	logger          zerolog.Logger
	durationDefault time.Duration
}

func NewKickCommand(service *Service, parent zerolog.Logger, durationDefault time.Duration) *KickCommand {
	return &KickCommand{
		service:         service,
		logger:          parent.With().Str("command", "kick").Logger(),
		durationDefault: durationDefault,
	}
}

func (c *KickCommand) Data() discordgo.ApplicationCommand {
	var DMPermission bool = false

	return discordgo.ApplicationCommand{
		Name:         "kick",
		Description:  "Schedule a user to be kicked from voice chat after a set time.",
		DMPermission: &DMPermission,
		Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionUser,
				Name:        "user",
				Description: "The user to kick.",
				Required:    true,
			},
			{
				Type:        discordgo.ApplicationCommandOptionString,
				Name:        "duration",
				Description: fmt.Sprintf("Time until kick (e.g. \"10m\", \"1h30m\"). Defaults to %s.", c.durationDefault),
				Required:    false,
			},
		},
	}
}

// PermissionRequired tells the permission middleware to check that the member
// has the `autokick.kick` permission before executing this command.
func (c *KickCommand) PermissionRequired() []string {
	return []string{"autokick.kick"}
}

func (c *KickCommand) Execute(ctx context.Context, s *discordgo.Session, i *discordgo.InteractionCreate) error {
	data := i.ApplicationCommandData()

	if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{Flags: discordgo.MessageFlagsEphemeral},
	}); err != nil {
		return fmt.Errorf("defer response: %w", err)
	}

	return c.handleKick(s, i, data.Options)
}

func (c *KickCommand) handleKick(s *discordgo.Session, i *discordgo.InteractionCreate, opts []*discordgo.ApplicationCommandInteractionDataOption) error {
	targetID, err := api.GetUserOption(i, opts, "user")
	if err != nil {
		return replyError(i, s, "Could not resolve the user option.")
	}

	durationStr := api.GetStringDefaultOption(opts, "duration", "")
	duration, err := parseDuration(durationStr, c.durationDefault)
	if err != nil {
		return replyError(i, s, fmt.Sprintf("Invalid duration: %v", err))
	}

	guildID := i.GuildID

	// Find target's current voice channel.
	vcState, err := s.State.VoiceState(guildID, targetID)
	if err != nil || vcState == nil || vcState.ChannelID == "" {
		return replyError(i, s, "That user is not currently in a voice channel.")
	}

	c.service.ScheduleKick(guildID, targetID, vcState.ChannelID, duration)

	return replySuccess(i, s, "<@"+targetID+"> will be kicked from voice channel after "+duration.String()+".")
}
