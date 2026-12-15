package autokick

import (
	"context"
	"time"

	"github.com/DownloadableFox/twotto-v2/internal/api"
	"github.com/bwmarrin/discordgo"
	"github.com/rs/zerolog"
)

var _ api.Event[discordgo.VoiceStateUpdate] = (*AutokickVoiceStateEvent)(nil)

type AutokickVoiceStateEvent struct {
	logger  zerolog.Logger
	service *Service
}

func NewAutokickVoiceStateEvent(parent zerolog.Logger, service *Service) *AutokickVoiceStateEvent {
	return &AutokickVoiceStateEvent{
		logger:  parent.With().Str("event", "voice-state-update").Logger(),
		service: service,
	}
}

// Data implements api.Event.
func (e *AutokickVoiceStateEvent) Data() api.EventData {
	return api.EventData{Name: "autokick-voice-state-update"}
}

// Execute implements api.Event.
func (e *AutokickVoiceStateEvent) Execute(ctx context.Context, s *discordgo.Session, v *discordgo.VoiceStateUpdate) error {
	// Ignore our own voice states to prevent self-kick loops.
	if v.UserID == s.State.User.ID {
		return nil
	}

	// Determine old channel from BeforeUpdate.
	oldChannel := ""
	if v.BeforeUpdate != nil {
		oldChannel = v.BeforeUpdate.ChannelID
	}

	newChannel := v.ChannelID

	// Detect channel joins vs leaves vs moves.
	switch {
	case newChannel == "" && oldChannel != "":
		// Left a channel → remove pending kick if any.
		e.service.Remove(v.GuildID, v.UserID)

	case oldChannel == "" && newChannel != "":
		// Joined a channel → auto-schedule kick with default duration.
		e.service.ScheduleKick(v.GuildID, v.UserID, newChannel, 15*time.Minute)

	case oldChannel != "" && newChannel != "" && oldChannel != newChannel:
		// Moved between channels → cancel old timer, reschedule on new channel.
		if e.service.CancelKick(v.GuildID, v.UserID) {
			e.service.ScheduleKick(v.GuildID, v.UserID, newChannel, 15*time.Minute)
		}
	}

	return nil
}
