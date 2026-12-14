package ledger

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/DownloadableFox/twotto-v2/internal/api"
	"github.com/bwmarrin/discordgo"
)

func mentionUser(id string) string { return "<@" + id + ">" }

// renderEmbed sends an embed to the guild's log channel, optionally attaching
// image files inline alongside the embed content.
func (svc *Service) renderEmbed(ctx context.Context, logChannelID string, embed *discordgo.MessageEmbed, files []*discordgo.File) {
	if len(files) > 0 {
		msg := &discordgo.MessageSend{
			Embeds: []*discordgo.MessageEmbed{embed},
			Files:  files,
		}
		if _, err := svc.client.ChannelMessageSendComplex(logChannelID, msg); err != nil {
			logError("send embed+files", err)
		}
		return
	}
	if _, err := svc.client.ChannelMessageSendEmbed(logChannelID, embed); err != nil {
		logError("send embed", err)
	}
}

// downloadAndAttachImage downloads an image URL and returns a discordgo.File.
func downloadAndAttachImage(httpClient *http.Client, att *Attachment, maxBytes int) *discordgo.File {
	resp, err := httpClient.Get(att.URL)
	if err != nil || resp == nil {
		return nil
	}
	defer resp.Body.Close()

	contentLength := resp.ContentLength
	maxLen := maxBytes
	if contentLength > 0 && contentLength < int64(maxLen) {
		maxLen = int(contentLength)
	}

	data, err := io.ReadAll(io.LimitReader(resp.Body, int64(maxLen)+1))
	if err != nil || len(data) == 0 {
		return nil
	}
	if int64(len(data)) > int64(maxLen) {
		data = data[:maxLen]
	}

	return &discordgo.File{
		Name:   att.Filename,
		Reader: bytes.NewReader(data),
	}
}

func (svc *Service) sendEditEmbed(ctx context.Context, guildID, channelID, messageID string, prevContent, newContent string, author *discordgo.User, createdUnix int64) {
	logChannel := svc.GetLogChannel(ctx, guildID)
	if logChannel == "" {
		return
	}

	url := fmt.Sprintf("https://discord.com/channels/%s/%s/%s", guildID, channelID, messageID)
	footer := fmt.Sprintf("%s • %s", messageID, formatTimestamp(createdUnix))

	userMention := ""
	userIdString := ""
	if author != nil {
		userMention = author.Mention()
		userIdString = fmt.Sprintf("`%s` /\n `%s`", author.ID, author.String())
	}

	embed := &discordgo.MessageEmbed{
		Title: "Message Edited",
		Color: api.ColorInfo,
		Fields: []*discordgo.MessageEmbedField{
			{Name: "Content", Value: newContent},
			{Name: "Previous Content", Value: prevContent},
			{Name: "URL", Value: url},
			{Name: "Author Mention", Value: userMention, Inline: true},
			{Name: "Author ID/Tag", Value: userIdString, Inline: true},
			{Name: "Channel", Value: "<#" + channelID + ">", Inline: true},
		},
		Footer: &discordgo.MessageEmbedFooter{Text: footer},
	}

	files := svc.buildAttachmentFiles(ctx, messageID)

	svc.renderEmbed(ctx, logChannel, embed, files)
}

func (svc *Service) buildAttachmentFiles(ctx context.Context, messageID string) []*discordgo.File {
	attaches, err := svc.attachments.ByMessage(ctx, messageID)
	if err != nil || len(attaches) == 0 {
		return nil
	}

	// Only include image types.
	imageAttaches := make([]*Attachment, 0, len(attaches))
	for _, a := range attaches {
		ct := a.ContentType
		if ct == "" {
			continue
		}
		mediaType := strings.SplitN(ct, "/", 2)[0]
		if mediaType == "image" {
			imageAttaches = append(imageAttaches, a)
		}
	}
	if len(imageAttaches) == 0 {
		return nil
	}

	var files []*discordgo.File
	for _, att := range imageAttaches {
		if f := downloadAndAttachImage(svc.httpClient, att, svc.maxBlobBytes); f != nil {
			files = append(files, f)
		}
	}
	return files
}

func formatTimestamp(unix int64) string {
	if unix == 0 {
		return ""
	}
	return fmt.Sprintf("%d", unix)
}
