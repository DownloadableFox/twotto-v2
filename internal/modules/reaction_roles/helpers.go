package reaction_roles

import (
	"fmt"
	"strings"

	"github.com/bwmarrin/discordgo"
)

// editEmbed edits a pending deferred interaction response with an embed.
func editEmbed(i *discordgo.InteractionCreate, s *discordgo.Session, embed *discordgo.MessageEmbed) error {
	_, err := s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{
		Embeds: &[]*discordgo.MessageEmbed{embed},
	})
	return err
}

func mentionRole(roleID string) string {
	return fmt.Sprintf("<@&%s>", roleID)
}

// GetRoleFromCache fetches a role from discordgo's state cache.
func GetRoleFromCache(s *discordgo.Session, guildID, roleID string) (*discordgo.Role, error) {
	guild, err := s.State.Guild(guildID)
	if err != nil {
		return nil, err
	}
	for _, r := range guild.Roles {
		if r.ID == roleID {
			return r, nil
		}
	}
	return nil, fmt.Errorf("role %s not found in guild %s", roleID, guildID)
}

func join(items []string, sep string) string {
	if len(items) == 0 {
		return ""
	}
	return strings.Join(items, sep)
}
