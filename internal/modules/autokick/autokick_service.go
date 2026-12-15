package autokick

import (
	"sync"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/rs/zerolog"
)

// pendingKick holds state for a scheduled VC kick.
type pendingKick struct {
	cancel      func()
	scheduledAt time.Time
}

// Service manages per-guild+user kick timers and performs the actual VC disconnects.
type Service struct {
	logger zerolog.Logger
	client *discordgo.Session
	mu     sync.RWMutex
	kicks  map[string]*pendingKick // key = "guildID:user"
}

// NewService creates a new autokick service.
func NewService(parent zerolog.Logger, client *discordgo.Session) *Service {
	return &Service{
		logger: parent.With().Str("service", "autokick").Logger(),
		client: client,
		kicks:  make(map[string]*pendingKick),
	}
}

func (s *Service) kickKey(guildID, userID string) string {
	return guildID + ":" + userID
}

// ScheduleKick starts a timer that disconnects `userID` from their current
// voice channel after `duration`. Returns true if a previous entry was replaced.
func (s *Service) ScheduleKick(guildID, userID, channelID string, duration time.Duration) bool {
	key := s.kickKey(guildID, userID)

	s.mu.Lock()

	prev, exists := s.kicks[key]
	if exists {
		prev.cancel()
	}

	done := make(chan struct{})
	t := time.AfterFunc(duration, func() { close(done) })

	s.kicks[key] = &pendingKick{
		cancel:      func() { t.Stop() },
		scheduledAt: time.Now(),
	}
	s.mu.Unlock()

	go func() {
		<-done
		s.doKick(guildID, userID)
	}()

	if !exists {
		s.logger.Info().Str("guild_id", guildID).Str("user_id", userID).Str("channel_id", channelID).
			Dur("duration", duration).Msg("Scheduled autokick")
	}
	return exists
}

// GetPending returns the pending kick for `guildID:user`, or nil.
func (s *Service) GetPending(guildID, userID string) *pendingKick {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.kicks[s.kickKey(guildID, userID)]
}

// CancelKick cancels and removes the pending kick for `guildID:user`.
// Returns true if a kick was found and cancelled.
func (s *Service) CancelKick(guildID, userID string) bool {
	key := s.kickKey(guildID, userID)

	s.mu.Lock()
	pk, exists := s.kicks[key]
	if !exists {
		s.mu.Unlock()
		return false
	}
	pk.cancel()
	delete(s.kicks, key)
	s.mu.Unlock()

	s.logger.Debug().Str("guild_id", guildID).Str("user_id", userID).Msg("Cancelled autokick")
	return true
}

// Remove triggers — called when someone exits a VC to clean up stale entries.
func (s *Service) Remove(guildID, userID string) bool {
	return s.CancelKick(guildID, userID)
}

// doKick actually sends the Discord API request to disconnect a user.
func (s *Service) doKick(guildID, userID string) {
	endpoint := "/guilds/" + guildID + "/voice-members/" + userID

	_, err := s.client.Request("DELETE", endpoint, nil)

	// Clean up pending entry regardless of success/failure.
	s.mu.Lock()
	delete(s.kicks, s.kickKey(guildID, userID))
	s.mu.Unlock()

	if err != nil {
		s.logger.Error().Err(err).Str("guild_id", guildID).Str("user_id", userID).
			Msg("Failed to kick user from voice channel")
		return
	}

	s.logger.Info().Str("guild_id", guildID).Str("user_id", userID).
		Msg("User kicked from voice channel")
}
