package ledger

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/DownloadableFox/twotto-v2/internal/api"
	"github.com/bwmarrin/discordgo"
	"github.com/rs/zerolog/log"
)

type ledgerSettingsRepo interface {
	GetOrCreate(ctx context.Context, guildID string) (*Settings, error)
	EnabledOnly(ctx context.Context, guildID string, enabled bool) error
	LogChannelOnly(ctx context.Context, guildID string, chID string) error
}

type ledgerMsgRepo interface {
	CreateMessage(ctx context.Context, msg *Message) error
	UpdateMessageFlags(ctx context.Context, messageID string, isDeleted, isEdited bool) error
	GetMessage(ctx context.Context, messageID string) (*Message, error)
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
		maxBlobBytes: 6 * 1024 * 1024,
	}
}

func (svc *Service) IsEnabled(ctx context.Context, guildID string) bool {
	set, err := svc.settings.GetOrCreate(ctx, guildID)
	if err != nil {
		log.Error().Err(err).Str("guild_id", guildID).Msg("[ledger] failed to fetch settings")
		return false
	}
	return set.Enabled
}

func (svc *Service) SetEnabled(ctx context.Context, guildID string, enabled bool) error {
	return svc.settings.EnabledOnly(ctx, guildID, enabled)
}

func (svc *Service) GetLogChannel(ctx context.Context, guildID string) string {
	set, err := svc.settings.GetOrCreate(ctx, guildID)
	if err != nil {
		log.Error().Err(err).Str("guild_id", guildID).Msg("[ledger] failed to fetch settings")
		return ""
	}
	return set.LogChannel
}

func (svc *Service) SetLogChannel(ctx context.Context, guildID string, chID string) error {
	return svc.settings.LogChannelOnly(ctx, guildID, chID)
}

func (svc *Service) OnMessageCreate(c context.Context, s *discordgo.Session, m *discordgo.MessageCreate) {
	svc.handleMessageCreate(c, m.Message)
}

func (svc *Service) OnMessageEdit(c context.Context, s *discordgo.Session, m *discordgo.MessageUpdate) {
	svc.handleMessageEdit(c, m.Message)
}

func (svc *Service) OnMessageDelete(c context.Context, s *discordgo.Session, m *discordgo.MessageDelete) {
	svc.handleMessageDelete(c, m.GuildID, m.ChannelID, m.ID)
}

func (svc *Service) OnMessageDeleteBulk(c context.Context, s *discordgo.Session, m *discordgo.MessageDeleteBulk) {
	for _, msgID := range m.Messages {
		svc.messages.MarkAsDeleted(c, msgID)
	}
}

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

	svc.messages.UpdateMessageFlags(c, msg.ID, false, true)
	svc.contents.Append(c, msg.ID, msg.Content)
	storeAttachments(svc.httpClient, svc.attachments, c, msg, svc.maxBlobBytes)

	svc.sendEditEmbed(c, msg.GuildID, msg.ChannelID, msg.ID, prevContent, msg.Content, msg.Author, msg.Timestamp.Unix())
}

func (svc *Service) handleMessageDelete(c context.Context, guildID, channelID, messageID string) {
	if !svc.shouldLog(c, guildID) {
		return
	}

	msgRecord, err := svc.messages.GetMessage(c, messageID)
	if err != nil {
		logError("get deleted message", err, "message_id", messageID)
		return
	}

	var lastContent string
	if latest, err := svc.contents.Latest(c, messageID); err == nil && latest != nil {
		lastContent = latest.Text
	}

	// Get log channel
	logChannel := svc.GetLogChannel(c, guildID)
	if logChannel == "" {
		log.Debug().Msgf("[Ledger] Guild %s has logging enabled but no log channel set", guildID)
		return
	}

	svc.messages.UpdateMessageFlags(c, messageID, true, false)

	footer := fmt.Sprintf("%s • %s", messageID, msgRecord.CreatedAt.Format("01/02/2006, 3:04:05 PM"))

	url := fmt.Sprintf("https://discord.com/channels/%s/%s/%s", guildID, channelID, messageID)

	userMention := ""
	userIdString := ""
	if msgRecord.UserID != "" {
		if discordUser, err := svc.client.User(msgRecord.UserID); err == nil && discordUser != nil {
			userMention = discordUser.Mention()
			userIdString = fmt.Sprintf("`%s` /\n `%s`", discordUser.ID, discordUser.String())
		} else {
			userMention = mentionUser(msgRecord.UserID)
			userIdString = msgRecord.UserID
		}
	}

	embed := &discordgo.MessageEmbed{
		Title: "Message Deleted",
		Color: api.ColorError,
		Fields: []*discordgo.MessageEmbedField{
			{Name: "Content", Value: lastContent},
			{Name: "URL", Value: url},
			{Name: "Author Mention", Value: userMention, Inline: true},
			{Name: "Author ID/Tag", Value: userIdString, Inline: true},
			{Name: "Channel", Value: "<#" + channelID + ">", Inline: true},
		},
		Footer: &discordgo.MessageEmbedFooter{
			Text: footer,
		},
	}

	if _, err := svc.client.ChannelMessageSendEmbed(logChannel, embed); err != nil {
		logError("send delete embed", err)
	}
}
