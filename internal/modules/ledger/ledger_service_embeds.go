package ledger

import (
	"context"
	"fmt"

	"github.com/DownloadableFox/twotto-v2/internal/api"
	"github.com/bwmarrin/discordgo"
)

func mentionUser(id string) string { return "<@" + id + ">" }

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

	if _, err := svc.client.ChannelMessageSendEmbed(logChannel, embed); err != nil {
		logError("send edit embed", err)
	}
}

func formatTimestamp(unix int64) string {
	if unix == 0 {
		return ""
	}
	return fmt.Sprintf("%d", unix)
}
