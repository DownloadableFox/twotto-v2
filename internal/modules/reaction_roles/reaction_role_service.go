package reaction_roles

import (
	"context"

	"github.com/bwmarrin/discordgo"
	"github.com/rs/zerolog"
)

type Service struct {
	logger zerolog.Logger
	repo   *ReactionRoleRepository
	client *discordgo.Session
}

func newService(logger zerolog.Logger, repo *ReactionRoleRepository, client *discordgo.Session) *Service {
	return &Service{
		logger: logger.With().Str("service", "reaction_roles").Logger(),
		repo:   repo,
		client: client,
	}
}

// OnReactionAdd handles a user adding a reaction. It checks if any
// ReactionRole entry matches and assigns the corresponding role(s).
func (s *Service) OnReactionAdd(ctx context.Context, sesh *discordgo.Session, r *discordgo.MessageReactionAdd) error {
	config, err := s.repo.ByEmoji(ctx, r.GuildID, r.Emoji.Name)
	if err != nil || len(config) == 0 {
		return nil // not tracked
	}

	return s.assignRoles(ctx, sesh, r.GuildID, r.UserID, config)
}

func (s *Service) assignRoles(ctx context.Context, sesh *discordgo.Session, guildID, userID string, config []ReactionRole) error {
	for _, role := range config {
		if err := sesh.GuildMemberRoleAdd(guildID, userID, role.RoleID); err != nil {
			s.logger.Error().
				Str("guild_id", guildID).
				Str("user_id", userID).
				Str("role_id", role.RoleID).
				Err(err).
				Msg("[reaction_roles] Failed to add role")
		}
	}
	return nil
}

// OnReactionRemove handles a user removing a reaction. It strips all
// matching roles so they remain only if other configured reactions still apply.
func (s *Service) OnReactionRemove(ctx context.Context, sesh *discordgo.Session, r *discordgo.MessageReactionRemove) error {
	config, err := s.repo.ByEmoji(ctx, r.GuildID, r.Emoji.Name)
	if err != nil || len(config) == 0 {
		return nil
	}

	return s.removeRoles(ctx, sesh, r.GuildID, r.UserID, config)
}

func (s *Service) removeRoles(ctx context.Context, sesh *discordgo.Session, guildID, userID string, config []ReactionRole) error {
	member, err := sesh.GuildMember(guildID, userID)
	if err != nil {
		s.logger.Error().
			Str("guild_id", guildID).
			Str("user_id", userID).
			Err(err).
			Msg("[reaction_roles] Failed to fetch member for role removal")
		return nil
	}

	for _, cfg := range config {
		if contains(member.Roles, cfg.RoleID) {
			if err := sesh.GuildMemberRoleRemove(guildID, userID, cfg.RoleID); err != nil {
				s.logger.Error().
					Str("guild_id", guildID).
					Str("user_id", userID).
					Str("role_id", cfg.RoleID).
					Err(err).
					Msg("[reaction_roles] Failed to remove role")
			}
		}
	}

	return nil
}

func contains(slice []string, item string) bool {
	for _, v := range slice {
		if v == item {
			return true
		}
	}
	return false
}

// ExistsForEmojiAndRole checks if a specific emoji→role mapping exists.
func (s *Service) ExistsForEmojiAndRole(ctx context.Context, guildID, emoji, roleID string) (bool, error) {
	return s.repo.ExistsForEmojiAndRole(ctx, guildID, emoji, roleID)
}

// AllByGuild returns every mapping for a guild.
func (s *Service) AllByGuild(ctx context.Context, guildID string) ([]ReactionRole, error) {
	return s.repo.AllByGuild(ctx, guildID)
}
