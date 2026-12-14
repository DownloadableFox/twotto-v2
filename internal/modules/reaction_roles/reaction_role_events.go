package reaction_roles

import (
	"context"

	"github.com/DownloadableFox/twotto-v2/internal/api"
	"github.com/bwmarrin/discordgo"
	"github.com/rs/zerolog"
)

// ReactionAddEvent fires when a user adds a reaction.
type ReactionAddEvent struct {
	logger  zerolog.Logger
	service *Service
}

func NewReactionAddEvent(parent zerolog.Logger, service *Service) *ReactionAddEvent {
	return &ReactionAddEvent{
		logger:  parent.With().Str("event", "reaction-add").Logger(),
		service: service,
	}
}

func (e *ReactionAddEvent) Data() api.EventData {
	return api.EventData{Name: "reaction-roles-reaction-add", Once: false}
}

func (e *ReactionAddEvent) Execute(c context.Context, s *discordgo.Session, r *discordgo.MessageReactionAdd) error {
	// Ignore reactions outside guilds (DMs / PrivateChannels).
	if r.GuildID == "" {
		return nil
	}

	return e.service.OnReactionAdd(c, s, r)
}

// ReactionRemoveEvent fires when a user removes a reaction.
type ReactionRemoveEvent struct {
	logger  zerolog.Logger
	service *Service
}

func NewReactionRemoveEvent(parent zerolog.Logger, service *Service) *ReactionRemoveEvent {
	return &ReactionRemoveEvent{
		logger:  parent.With().Str("event", "reaction-remove").Logger(),
		service: service,
	}
}

func (e *ReactionRemoveEvent) Data() api.EventData {
	return api.EventData{Name: "reaction-roles-reaction-remove", Once: false}
}

func (e *ReactionRemoveEvent) Execute(c context.Context, s *discordgo.Session, r *discordgo.MessageReactionRemove) error {
	if r.GuildID == "" {
		return nil
	}

	return e.service.OnReactionRemove(c, s, r)
}
