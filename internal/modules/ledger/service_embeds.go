package ledger

import (
	"context"
	"fmt"
	"strings"

	"github.com/bwmarrin/discordgo"
	"github.com/DownloadableFox/twotto-v2/internal/api"
)

// ── Delete-embed construction & dispatch ──────────────────────

func (svc *Service) sendDeleteEmbed(ctx context.Context, guildID, channelID, messageID string, content string, fullMsg *discordgo.Message) {
	logChannel := svc.GetLogChannel(ctx, guildID)
	if logChannel == "" {
		return
	}

	attribs := fetchMessageAttributes(svc.client, guildID, channelID, messageID)

	embed := buildDeleteEmbed(attribs, content, messageID)
	if _, err := svc.client.ChannelMessageSendEmbed(logChannel, embed); err != nil {
		logError("send delete embed", err)
	}
}

type messageAttribs struct {
	AuthorID   string
	AuthorName string
	Channel    string
	CreatedAt  int64 // Unix timestamp for Discord <t:{ts}:R> formatting
}

func fetchMessageAttributes(client *discordgo.Session, guildID, channelID, messageID string) messageAttribs {
	msg, err := client.ChannelMessage(channelID, messageID)
	if err != nil || msg == nil {
		return messageAttribs{}
	}
	ts := msg.Timestamp.Unix()
	return messageAttribs{
		AuthorID:   msg.Author.ID,
		AuthorName: msg.Author.Username,
		Channel:    `<#` + channelID + `>`,
		CreatedAt:  ts,
	}
}

func extractContentText(msg *discordgo.Message) string {
	if msg == nil {
		return "```\n(no content available)\n```"
	}
	text := sanitizeContent(msg.Content)
	if text == "" {
		return "```\n(empty message)\n```"
	}
	return "```\n" + text + "\n```"
}

func buildDeleteEmbed(a messageAttribs, content, messageID string) *discordgo.MessageEmbed {
	fields := make([]*discordgo.MessageEmbedField, 0, 4)

	if a.AuthorID != "" {
		fields = append(fields, field("Author", fmt.Sprintf("%s (`%s`)", mentionUser(a.AuthorID), a.AuthorName)))
	}
	if content != "" {
		fields = append(fields, field("Content", content))
	}
	if a.Channel != "" {
		fields = append(fields, field("Channel", a.Channel))
	}

	url := fmt.Sprintf("https://discord.com/channels/%s/%s/%s", "0", "0", messageID)

	footer := messageID

	return &discordgo.MessageEmbed{
		Title:       "Message Deleted",
		Color:       api.ColorWarning,
		Description: "[View in Discord](" + url + ")",
		Fields:      fields,
		Footer: &discordgo.MessageEmbedFooter{
			Text: footer,
		},
	}
}

func mentionUser(id string) string { return "<@" + id + ">" }

func field(name, value string) *discordgo.MessageEmbedField {
	return &discordgo.MessageEmbedField{Name: name, Value: value}
}

// ── Edit-embed construction & dispatch ────────────────────────

func (svc *Service) sendEditEmbed(ctx context.Context, guildID, channelID, messageID string, prevContent, newContent string, author *discordgo.User, createdUnix int64) {
	logChannel := svc.GetLogChannel(ctx, guildID)
	if logChannel == "" {
		return
	}

	url := fmt.Sprintf("https://discord.com/channels/%s/%s/%s", "0", channelID, messageID)
	footer := fmt.Sprintf("%s • %s", messageID, formatTimestamp(createdUnix))

	embed := &discordgo.MessageEmbed{
		Title:       "Message Edited",
		Color:       api.ColorInfo,
		Description: "[View in Discord](" + url + ")",
		Fields: []*discordgo.MessageEmbedField{
			field("Previous Content", wrapCode(prevContent)),
			field("New Content", wrapCode(newContent)),
			field("Author", fmt.Sprintf("%s (`%s`)", mentionUser(author.ID), author.Username+"#"+author.Discriminator)),
			field("Channel", `<#`+channelID+`>`),
		},
		Footer: &discordgo.MessageEmbedFooter{Text: footer},
	}

	if _, err := svc.client.ChannelMessageSendEmbed(logChannel, embed); err != nil {
		logError("send edit embed", err)
	}
}

// formatTimestamp returns a Unix timestamp suitable for Discord's <t:{ts}:R>.
func formatTimestamp(unix int64) string {
	if unix == 0 {
		return ""
	}
	return fmt.Sprintf("%d", unix)
}

// wrapCode wraps text in backticks; falls back to a placeholder if empty.
func wrapCode(text string) string {
	t := strings.TrimSpace(text)
	if t == "" {
		return "`(empty message)`"
	}
	return "```\n" + sanitizeContent(t) + "\n```"
}
