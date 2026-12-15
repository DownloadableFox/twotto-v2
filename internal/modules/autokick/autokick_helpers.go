package autokick

import (
	"fmt"
	"time"

	"github.com/DownloadableFox/twotto-v2/internal/api"
	"github.com/bwmarrin/discordgo"
)

// replySuccess responds to an interaction with a green success embed.
func replySuccess(i *discordgo.InteractionCreate, s *discordgo.Session, desc string) error {
	return replyEmbed(i, s, &discordgo.MessageEmbed{
		Title:       "Success",
		Color:       api.ColorSuccess,
		Description: desc,
	})
}

// replyError responds to an interaction with a red error embed.
func replyError(i *discordgo.InteractionCreate, s *discordgo.Session, desc string) error {
	return replyEmbed(i, s, &discordgo.MessageEmbed{
		Title:       "Error",
		Color:       api.ColorError,
		Description: desc,
	})
}

// replyEmbed edits the pending deferred interaction response with the given embed.
func replyEmbed(i *discordgo.InteractionCreate, s *discordgo.Session, embed *discordgo.MessageEmbed) error {
	_, err := s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{
		Embeds: &[]*discordgo.MessageEmbed{embed},
	})
	return err
}

// parseDuration parses a duration string, falling back to def when empty.
// Enforces a minimum of 1 second and maximum of 4 hours.
func parseDuration(raw string, def time.Duration) (time.Duration, error) {
	if raw == "" {
		return def, nil
	}
	d, err := time.ParseDuration(raw)
	if err != nil {
		return 0, fmt.Errorf("invalid duration %q: must be Go duration format like \"10m\" or \"1h30m\"", raw)
	}
	if d <= 0 || d > 4*time.Hour {
		return 0, fmt.Errorf("duration must be between 1 second and 4 hours")
	}
	return d, nil
}
