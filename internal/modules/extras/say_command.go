package extras

import (
	"context"
	"fmt"

	"github.com/DownloadableFox/twotto-v2/internal/api"
	"github.com/DownloadableFox/twotto-v2/internal/modules/permissions"
	"github.com/bwmarrin/discordgo"
	"github.com/rs/zerolog"
)

var _ api.Command = (*SayCommand)(nil)
var _ permissions.CommandWithPermissions = (*SayCommand)(nil)

type SayCommand struct {
	logger zerolog.Logger
}

func NewSayCommand(parent zerolog.Logger) *SayCommand {
	return &SayCommand{
		logger: parent.With().Str("command", "say").Logger(),
	}
}

func (c *SayCommand) Data() discordgo.ApplicationCommand {
	return discordgo.ApplicationCommand{
		Name:        "say",
		Description: "Say something as the bot!",
		Options: []*discordgo.ApplicationCommandOption{
			{
				Name:        "message",
				Description: "The message to send.",
				Type:        discordgo.ApplicationCommandOptionString,
				Required:    true,
			},
		},
	}
}

func (c *SayCommand) PermissionRequired() []string {
	return []string{"extras.say.command"}
}

func (c *SayCommand) Execute(ctx context.Context, s *discordgo.Session, i *discordgo.InteractionCreate) error {
	// Defer response
	if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{Flags: discordgo.MessageFlagsEphemeral},
	}); err != nil {
		return fmt.Errorf("defer response: %w", err)
	}

	data := i.ApplicationCommandData()
	message := data.Options[0].StringValue()

	// Send the message in the target channel
	if _, err := s.ChannelMessageSend(i.ChannelID, message); err != nil {
		return fmt.Errorf("send message: %w", err)
	}

	// Update the ephemeral interaction with an embed confirmation
	embed := &discordgo.MessageEmbed{
		Title:       "Message Sent",
		Description: message,
		Color:       api.ColorSuccess,
	}

	if _, err := s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{
		Embeds: &[]*discordgo.MessageEmbed{embed},
	}); err != nil {
		return fmt.Errorf("edit response: %w", err)
	}

	return nil
}
