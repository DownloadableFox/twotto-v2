package ledger

import (
	"fmt"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/DownloadableFox/twotto-v2/internal/api"
	"gorm.io/gorm"
)

// newLedgerRepos bundles all repository instances for reuse between Events() and Commands().
type ledgerRepos struct {
	settings    ledgerSettingsRepo
	messages    ledgerMsgRepo
	contents    ledgerContentRepo
	attachments ledgerAttachmentRepo
}

func newLedgerRepos(db *gorm.DB) ledgerRepos {
	return ledgerRepos{
		settings:    NewSettingsRepo(db),
		messages:    NewMsgRepo(db),
		contents:    NewContentRepo(db),
		attachments: NewAttachmentRepo(db),
	}
}

// ── Slash-command option helpers ──────────────────────────────

// getOptionChannelID extracts a channel ID from a list of application-command options.
func getOptionChannelID(opts []*discordgo.ApplicationCommandInteractionDataOption, name string) (string, error) {
	for _, o := range opts {
		if o.Name != name {
			continue
		}
		ch := o.ChannelValue(nil) // session=nil; ChannelValue returns the struct from Resolved
		if ch == nil {
			return "", fmt.Errorf("option %q is not a valid channel", name)
		}
		return ch.ID, nil
	}
	return "", fmt.Errorf("option %q not found", name)
}

// ── Interaction-response helpers ──────────────────────────────

// replySuccess sends an ephemeral success embed to a deferred interaction.
func replySuccess(i *discordgo.InteractionCreate, s *discordgo.Session, desc string) error {
	return replyEmbed(i, s, &discordgo.MessageEmbed{
		Title:       "Success",
		Color:       api.ColorSuccess,
		Description: desc,
	})
}

// replyError sends an ephemeral error embed to a deferred interaction.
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

// mentionChannel formats a channel ID as a Discord channel mention.
func mentionChannel(id string) string {
	if id == "" {
		return "`none`"
	}
	return "<#" + id + ">"
}

// formatTimeDiscordStyle produces a Unix timestamp suitable for Discord's
// <t:{ts}:R> relative-time rendering (e.g. "2 days ago").
func formatTimeDiscordStyle(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return fmt.Sprintf("%d", t.Unix())
}
