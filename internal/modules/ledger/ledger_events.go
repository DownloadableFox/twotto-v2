package ledger

import (
	"context"

	"github.com/bwmarrin/discordgo"
	"github.com/DownloadableFox/twotto-v2/internal/api"
	"github.com/rs/zerolog"
)

// ── Event types ───────────────────────────────────────────────

type LedgerOnMessageCreateEvent struct {
	logger  zerolog.Logger
	service *Service
}

func NewLedgerOnMessageCreateEvent(logger zerolog.Logger, service *Service) *LedgerOnMessageCreateEvent {
	return &LedgerOnMessageCreateEvent{
		logger:  logger.With().Str("event", "message-create").Logger(),
		service: service,
	}
}

func (e *LedgerOnMessageCreateEvent) Data() api.EventData {
	return api.EventData{Name: "ledger-message-create"}
}

func (e *LedgerOnMessageCreateEvent) Execute(c context.Context, s *discordgo.Session, m *discordgo.MessageCreate) error {
	e.service.OnMessageCreate(c, s, m)
	return nil
}

// ── MessageEditEvent ──────────────────────────────────────────

type LedgerOnMessageEditEvent struct {
	logger  zerolog.Logger
	service *Service
}

func NewLedgerOnMessageEditEvent(logger zerolog.Logger, service *Service) *LedgerOnMessageEditEvent {
	return &LedgerOnMessageEditEvent{
		logger:  logger.With().Str("event", "message-edit").Logger(),
		service: service,
	}
}

func (e *LedgerOnMessageEditEvent) Data() api.EventData {
	return api.EventData{Name: "ledger-message-edit"}
}

func (e *LedgerOnMessageEditEvent) Execute(c context.Context, s *discordgo.Session, m *discordgo.MessageUpdate) error {
	if m.Author == nil || m.Author.Bot {
		return nil
	}
	e.service.OnMessageEdit(c, s, m)
	return nil
}

// ── MessageDeleteEvent ────────────────────────────────────────

type LedgerOnMessageDeleteEvent struct {
	logger  zerolog.Logger
	service *Service
}

func NewLedgerOnMessageDeleteEvent(logger zerolog.Logger, service *Service) *LedgerOnMessageDeleteEvent {
	return &LedgerOnMessageDeleteEvent{
		logger:  logger.With().Str("event", "message-delete").Logger(),
		service: service,
	}
}

func (e *LedgerOnMessageDeleteEvent) Data() api.EventData {
	return api.EventData{Name: "ledger-message-delete"}
}

func (e *LedgerOnMessageDeleteEvent) Execute(c context.Context, s *discordgo.Session, m *discordgo.MessageDelete) error {
	e.service.OnMessageDelete(c, s, m)
	return nil
}

// ── MessageDeleteBulkEvent ────────────────────────────────────

type LedgerOnMessageDeleteBulkEvent struct {
	logger  zerolog.Logger
	service *Service
}

func NewLedgerOnMessageDeleteBulkEvent(logger zerolog.Logger, service *Service) *LedgerOnMessageDeleteBulkEvent {
	return &LedgerOnMessageDeleteBulkEvent{
		logger:  logger.With().Str("event", "message-delete-bulk").Logger(),
		service: service,
	}
}

func (e *LedgerOnMessageDeleteBulkEvent) Data() api.EventData {
	return api.EventData{Name: "ledger-message-delete-bulk"}
}

func (e *LedgerOnMessageDeleteBulkEvent) Execute(c context.Context, s *discordgo.Session, m *discordgo.MessageDeleteBulk) error {
	// Bulk deletes only provide message IDs; we mark each one as deleted.
	for _, msgID := range m.Messages {
		e.service.messages.MarkAsDeleted(c, msgID)
	}
	return nil
}
