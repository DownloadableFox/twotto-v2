package ledger

import (
	"context"

	"github.com/bwmarrin/discordgo"
	"github.com/DownloadableFox/twotto-v2/internal/api"
	"github.com/rs/zerolog"
)

// ── Event types ───────────────────────────────────────────────

type OnMessageCreateEvent struct {
	logger  zerolog.Logger
	service *Service
}

func NewOnMessageCreateEvent(logger zerolog.Logger, service *Service) *OnMessageCreateEvent {
	return &OnMessageCreateEvent{
		logger:  logger.With().Str("event", "message-create").Logger(),
		service: service,
	}
}

func (e *OnMessageCreateEvent) Data() api.EventData {
	return api.EventData{Name: "ledger-message-create"}
}

func (e *OnMessageCreateEvent) Execute(c context.Context, s *discordgo.Session, m *discordgo.MessageCreate) error {
	e.service.OnMessageCreate(c, s, m)
	return nil
}

// ── MessageEditEvent ──────────────────────────────────────────

type OnMessageEditEvent struct {
	logger  zerolog.Logger
	service *Service
}

func NewOnMessageEditEvent(logger zerolog.Logger, service *Service) *OnMessageEditEvent {
	return &OnMessageEditEvent{
		logger:  logger.With().Str("event", "message-edit").Logger(),
		service: service,
	}
}

func (e *OnMessageEditEvent) Data() api.EventData {
	return api.EventData{Name: "ledger-message-edit"}
}

func (e *OnMessageEditEvent) Execute(c context.Context, s *discordgo.Session, m *discordgo.MessageUpdate) error {
	if m.Author == nil || m.Author.Bot {
		return nil
	}
	e.service.OnMessageEdit(c, s, m)
	return nil
}

// ── MessageDeleteEvent ────────────────────────────────────────

type OnMessageDeleteEvent struct {
	logger  zerolog.Logger
	service *Service
}

func NewOnMessageDeleteEvent(logger zerolog.Logger, service *Service) *OnMessageDeleteEvent {
	return &OnMessageDeleteEvent{
		logger:  logger.With().Str("event", "message-delete").Logger(),
		service: service,
	}
}

func (e *OnMessageDeleteEvent) Data() api.EventData {
	return api.EventData{Name: "ledger-message-delete"}
}

func (e *OnMessageDeleteEvent) Execute(c context.Context, s *discordgo.Session, m *discordgo.MessageDelete) error {
	e.service.OnMessageDelete(c, s, m)
	return nil
}

// ── MessageDeleteBulkEvent ────────────────────────────────────

type OnMessageDeleteBulkEvent struct {
	logger  zerolog.Logger
	service *Service
}

func NewOnMessageDeleteBulkEvent(logger zerolog.Logger, service *Service) *OnMessageDeleteBulkEvent {
	return &OnMessageDeleteBulkEvent{
		logger:  logger.With().Str("event", "message-delete-bulk").Logger(),
		service: service,
	}
}

func (e *OnMessageDeleteBulkEvent) Data() api.EventData {
	return api.EventData{Name: "ledger-message-delete-bulk"}
}

func (e *OnMessageDeleteBulkEvent) Execute(c context.Context, s *discordgo.Session, m *discordgo.MessageDeleteBulk) error {
	// Bulk deletes only provide message IDs; we mark each one as deleted.
	for _, msgID := range m.Messages {
		e.service.messages.MarkAsDeleted(c, msgID)
	}
	return nil
}
