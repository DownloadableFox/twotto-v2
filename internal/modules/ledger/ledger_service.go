package ledger

import (
	"context"
	"net/http"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/rs/zerolog/log"
)

type ledgerSettingsRepo interface {
	GetOrCreate(ctx context.Context, guildID string) (*Settings, error)
	EnabledOnly(ctx context.Context, guildID string, enabled bool) error
	LogChannelOnly(ctx context.Context, guildID string, chID string) error
}

type ledgerMsgRepo interface {
	Upsert(ctx context.Context, msg *Message) error
	MarkAsDeleted(ctx context.Context, messageID string) error
	MarkAsEdited(ctx context.Context, messageID string) error
	LastMessage(ctx context.Context, guildID string) (*Message, error)
}

type ledgerContentRepo interface {
	Append(ctx context.Context, msgID, text string) error
	Latest(ctx context.Context, msgID string) (*Content, error)
}

type ledgerAttachmentRepo interface {
	Append(ctx context.Context, att *Attachment) error
	ByMessage(ctx context.Context, msgID string) ([]*Attachment, error)
}

// Service implements the core logging logic across the three event types
// (create, edit, delete) plus the command-facing enable/disable operations.
type Service struct {
	settings     ledgerSettingsRepo
	messages     ledgerMsgRepo
	contents     ledgerContentRepo
	attachments  ledgerAttachmentRepo
	client       *discordgo.Session
	httpClient   *http.Client
	maxBlobBytes int
}

func NewService(settings ledgerSettingsRepo, messages ledgerMsgRepo, contents ledgerContentRepo,
	attachments ledgerAttachmentRepo, client *discordgo.Session) *Service {
	return &Service{
		settings:     settings,
		messages:     messages,
		contents:     contents,
		attachments:  attachments,
		client:       client,
		httpClient:   &http.Client{Timeout: 15 * time.Second},
		maxBlobBytes: 6 * 1024 * 1024, // 6 MB per attached file
	}
}

// ── Config helpers ────────────────────────────────────────────

// IsEnabled returns whether ledger logging is active for the given guild.
func (svc *Service) IsEnabled(ctx context.Context, guildID string) bool {
	set, err := svc.settings.GetOrCreate(ctx, guildID)
	if err != nil {
		log.Error().Err(err).Str("guild_id", guildID).Msg("[ledger] failed to fetch settings")
		return false
	}
	return set.Enabled
}

// SetEnabled toggles ledger logging on/off for a guild.
func (svc *Service) SetEnabled(ctx context.Context, guildID string, enabled bool) error {
	return svc.settings.EnabledOnly(ctx, guildID, enabled)
}

// GetLogChannel returns the configured log channel ID, or empty string if none.
func (svc *Service) GetLogChannel(ctx context.Context, guildID string) string {
	set, err := svc.settings.GetOrCreate(ctx, guildID)
	if err != nil {
		log.Error().Err(err).Str("guild_id", guildID).Msg("[ledger] failed to fetch settings")
		return ""
	}
	return set.LogChannel
}

// SetLogChannel sets the target channel for log embeds.
func (svc *Service) SetLogChannel(ctx context.Context, guildID string, chID string) error {
	return svc.settings.LogChannelOnly(ctx, guildID, chID)
}

// ── Event handlers ────────────────────────────────────────────

// OnMessageCreate processes incoming message-create events. Messages from bots
// are silently ignored.
func (svc *Service) OnMessageCreate(c context.Context, s *discordgo.Session, m *discordgo.MessageCreate) {
	svc.handleMessageCreate(c, m.Message)
}

// OnMessageEdit processes incoming message-edit events. All author/bot/content
// guards live in the event handler so this method can delegate directly.
func (svc *Service) OnMessageEdit(c context.Context, s *discordgo.Session, m *discordgo.MessageUpdate) {
	svc.handleMessageEdit(c, m.Message)
}

// OnMessageDelete processes soft-delete events (author / content may be missing
// depending on intents).
func (svc *Service) OnMessageDelete(c context.Context, s *discordgo.Session, m *discordgo.MessageDelete) {
	svc.handleMessageDelete(c, nil, m.GuildID, m.ChannelID, m.ID)
}

// OnMessageDeleteBulk processes bulk-delete events carrying full message data.
func (svc *Service) OnMessageDeleteBulk(c context.Context, s *discordgo.Session, m *discordgo.MessageDeleteBulk) {
	for _, msgID := range m.Messages {
		svc.messages.MarkAsDeleted(c, msgID)
	}
}

// ── Internal helpers ──────────────────────────────────────────

func (svc *Service) shouldLog(ctx context.Context, guildID string) bool {
	if guildID == "" {
		return false
	}
	return svc.IsEnabled(ctx, guildID)
}

func (svc *Service) handleMessageCreate(c context.Context, msg *discordgo.Message) {
	if !svc.shouldLog(c, msg.GuildID) {
		return
	}

	storeMessageAndContent(svc.messages, svc.contents, c, msg)
	storeAttachments(svc.httpClient, svc.attachments, c, msg, svc.maxBlobBytes)
}

func (svc *Service) handleMessageEdit(c context.Context, msg *discordgo.Message) {
	if !svc.shouldLog(c, msg.GuildID) {
		return
	}

	prevContent := ""
	if latest, err := svc.contents.Latest(c, msg.ID); err == nil && latest != nil {
		prevContent = latest.Text
	}

	svc.messages.MarkAsEdited(c, msg.ID)
	svc.contents.Append(c, msg.ID, msg.Content)
	storeAttachments(svc.httpClient, svc.attachments, c, msg, svc.maxBlobBytes)

	svc.sendEditEmbed(c, msg.GuildID, msg.ChannelID, msg.ID, prevContent, msg.Content, msg.Author, msg.Timestamp.Unix())
}

func (svc *Service) handleMessageDelete(c context.Context, msg *discordgo.Message, guildID, channelID, messageID string) {
	if !svc.shouldLog(c, guildID) {
		return
	}

	content := extractContentText(msg)
	svc.messages.MarkAsDeleted(c, messageID)

	svc.sendDeleteEmbed(c, guildID, channelID, messageID, content, msg)
}
