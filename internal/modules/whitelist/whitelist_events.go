package whitelist

import (
	"context"
	"fmt"

	"github.com/DownloadableFox/twotto-v2/internal/api"
	"github.com/bwmarrin/discordgo"
	"github.com/rs/zerolog"
)

var _ api.Event[discordgo.GuildMemberAdd] = (*GuildMemberAddEvent)(nil)
var _ api.Event[discordgo.GuildBanAdd] = (*GuildBanAddEvent)(nil)

// GuildMemberAddEvent handles new members joining the guild.
type GuildMemberAddEvent struct {
	logger zerolog.Logger
	client *discordgo.Session
	service *Service
}

func NewGuildMemberAddEvent(parent zerolog.Logger, client *discordgo.Session, service *Service) *GuildMemberAddEvent {
	return &GuildMemberAddEvent{
		logger: parent.With().Str("event", "guild-member-add").Logger(),
		client: client,
		service: service,
	}
}

func (e *GuildMemberAddEvent) Data() api.EventData {
	return api.EventData{
		Name:   "whitelist-guild-member-add",
		Once:   false,
	}
}

func (e *GuildMemberAddEvent) Execute(c context.Context, s *discordgo.Session, m *discordgo.GuildMemberAdd) error {
	// Ignore bots
	if m.User.Bot {
		return nil
	}

	guildID := m.GuildID

	// Check if whitelist is enabled for this guild
	if !e.service.IsEnabled(c, guildID) {
		return nil
	}

	// If the user is not whitelisted, kick them with a DM
	if !IsWhitelisted(c, e.service.users, guildID, m.User.ID) {
		e.logger.Warn().Msgf("[Whitelist] %s (%s) joined but is not whitelisted. Kicking...", m.User.Username, m.User.ID)

		// Try to DM the user first
		if dm, err := s.UserChannelCreate(m.User.ID); err == nil {
			kickEmbed := &discordgo.MessageEmbed{
				Title:       "Sorry! :(",
				Description: fmt.Sprintf("You have been kicked from this server because you are not whitelisted.\nIf this is an error please contact <@556132236697665547>. Your user ID is `%s`.", m.User.ID),
				Color:       api.ColorWarning,
			}
			if _, err := s.ChannelMessageSendEmbed(dm.ID, kickEmbed); err != nil {
				e.logger.Debug().Err(err).Msg("[Whitelist] Failed to DM kicked user")
			}
		}

		// Kick the user
		if err := s.GuildMemberDeleteWithReason(guildID, m.User.ID, "Not whitelisted"); err != nil {
			e.logger.Error().Err(err).Msg("[Whitelist] Failed to kick non-whitelisted user")
		}
		return nil
	}

	// User is whitelisted — assign the default role if configured
	defaultRole := e.service.GetDefaultRole(c, guildID)
	if defaultRole == "" {
		return nil
	}

	if err := s.GuildMemberRoleAdd(guildID, m.User.ID, defaultRole); err != nil {
		e.logger.Error().Err(err).Msg("[Whitelist] Failed to assign default role to whitelisted user")
	}

	return nil
}

// GuildBanAddEvent handles auto-removing banned users from the whitelist.
type GuildBanAddEvent struct {
	logger  zerolog.Logger
	service *Service
}

func NewGuildBanAddEvent(parent zerolog.Logger, service *Service) *GuildBanAddEvent {
	return &GuildBanAddEvent{
		logger:  parent.With().Str("event", "guild-ban-add").Logger(),
		service: service,
	}
}

func (e *GuildBanAddEvent) Data() api.EventData {
	return api.EventData{
		Name: "whitelist-guild-ban-add",
		Once: false,
	}
}

func (e *GuildBanAddEvent) Execute(c context.Context, s *discordgo.Session, b *discordgo.GuildBanAdd) error {
	// Ignore bots
	if b.User.Bot {
		return nil
	}

	guildID := b.GuildID

	// Only act if remove-on-ban is configured for this guild
	if !e.service.IsRemoveOnBan(c, guildID) {
		return nil
	}

	// Only remove from whitelist if they were whitelisted
	if !IsWhitelisted(c, e.service.users, guildID, b.User.ID) {
		return nil
	}

	e.logger.Warn().Msgf("[Whitelist] %s (%s) was banned. Removing from whitelist...", b.User.Username, b.User.ID)

	if err := e.service.Remove(c, guildID, b.User.ID); err != nil {
		e.logger.Error().Err(err).Msg("[Whitelist] Failed to remove banned user from whitelist")
	}

	return nil
}
