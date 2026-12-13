package whitelist

import (
	"fmt"

	"github.com/DownloadableFox/twotto-v2/internal/api"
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

// getUserIDOption extracts a user ID from command options by name.
// discordgo resolves User options to strings directly on option.Value.
func getUserIDOption(s *discordgo.Session, i *discordgo.InteractionCreate, options []*discordgo.ApplicationCommandInteractionDataOption, name string) (string, error) {
	for _, opt := range options {
		if opt.Name == name {
			if opt.Type != discordgo.ApplicationCommandOptionUser {
				return "", api.ErrOptionUnexpectedType
			}

			// Strategy 1: Direct string value from Resolved map
			if cmdData, ok := i.Data.(*discordgo.ApplicationCommandInteractionData); ok {
				if cmdData.Resolved != nil {
					if user, exists := cmdData.Resolved.Users[opt.Value.(string)]; exists {
						return user.ID, nil
					}
				}
			}

			// Strategy 2: Numeric value from JSON float
			if v, ok := opt.Value.(float64); ok {
				return fmt.Sprintf("%.0f", v), nil
			}

			// Strategy 3: Raw string value (shouldn't happen but just in case)
			if v, ok := opt.Value.(string); ok && v != "" {
				return v, nil
			}

			return "", api.ErrOptionNotFound
		}
	}
	return "", api.ErrOptionNotFound
}

// getRoleIDOption extracts a role ID from command options by name.
func getRoleIDOption(s *discordgo.Session, i *discordgo.InteractionCreate, options []*discordgo.ApplicationCommandInteractionDataOption, name string) (string, error) {
	for _, opt := range options {
		if opt.Name == name {
			if opt.Type != discordgo.ApplicationCommandOptionRole {
				return "", api.ErrOptionUnexpectedType
			}

			// Strategy 1: Direct string value from Resolved map
			if cmdData, ok := i.Data.(*discordgo.ApplicationCommandInteractionData); ok {
				if cmdData.Resolved != nil {
					if _, exists := cmdData.Resolved.Roles[opt.Value.(string)]; exists {
						return opt.Value.(string), nil
					}
				}
			}

			// Strategy 2: Numeric value from JSON float
			if v, ok := opt.Value.(float64); ok {
				return fmt.Sprintf("%.0f", v), nil
			}

			// Strategy 3: Raw string value
			if v, ok := opt.Value.(string); ok && v != "" {
				return v, nil
			}

			return "", api.ErrOptionNotFound
		}
	}
	return "", api.ErrOptionNotFound
}
