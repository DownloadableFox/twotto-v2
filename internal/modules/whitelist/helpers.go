package whitelist

import (
	"fmt"

	"github.com/bwmarrin/discordgo"
)

// formatMention converts a user ID into a Discord mention string.
func formatMention(userID string) string {
	return fmt.Sprintf("<@%s>", userID)
}

// editEmbed edits the pending deferred interaction response with an embed.
func editEmbed(i *discordgo.InteractionCreate, s *discordgo.Session, embed *discordgo.MessageEmbed) error {
	_, err := s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{
		Embeds: &[]*discordgo.MessageEmbed{embed},
	})
	return err
}
