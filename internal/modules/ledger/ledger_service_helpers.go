package ledger

import (
	"context"
	"io"
	"net/http"
	"strings"

	"github.com/bwmarrin/discordgo"
	"github.com/rs/zerolog/log"
)

// ── Message / content persistence helpers ─────────────────────

func storeMessageAndContent(messages ledgerMsgRepo, contents ledgerContentRepo, ctx context.Context, msg *discordgo.Message) {
	m := &Message{
		MessageID: msg.ID,
		GuildID:   msg.GuildID,
		ChannelID: msg.ChannelID,
		UserID:    msg.Author.ID,
	}

	if err := messages.Upsert(ctx, m); err != nil {
		logError("store message", err, "message_id", msg.ID)
		return
	}

	if err := contents.Append(ctx, msg.ID, sanitizeContent(msg.Content)); err != nil {
		logError("store content", err, "message_id", msg.ID)
	}
}

func logError(op string, err error, kvs ...any) {
	args := append([]any{"op", op}, kvs...)
	log.Error().Err(err).Fields(args).Msgf("[ledger] %s failed", op)
}

func sanitizeContent(raw string) string {
	text := strings.ReplaceAll(raw, "`", "")
	if len(text) > 4096 {
		text = text[:4093] + "..."
	}
	return text
}

// ── Attachment helpers ────────────────────────────────────────

func storeAttachments(httpClient *http.Client, repo ledgerAttachmentRepo, ctx context.Context,
	msg *discordgo.Message, maxBytes int) {

	for _, att := range msg.Attachments {
		if !isValidAttachment(att) {
			continue
		}

		var blob []byte
		if httpClient != nil {
			blob = downloadAttachment(httpClient, att.URL, maxBytes)
		}

		a := &Attachment{
			MessageID:   msg.ID,
			URL:         att.URL,
			Filename:    att.Filename,
			Size:        int64(att.Size),
			ContentType: att.ContentType,
			Blob:        blob,
		}

		if err := repo.Append(ctx, a); err != nil {
			logError("store attachment", err,
				"message_id", msg.ID,
				"filename", att.Filename,
				"url", att.URL)
		}
	}
}

func isValidAttachment(att *discordgo.MessageAttachment) bool {
	if att == nil || att.URL == "" {
		return false
	}
	// Skip spoiler images until further notice.
	if strings.HasPrefix(att.Filename, "SPOILER_") {
		return false
	}
	// Only store when size is non-zero (Discord may omit size for remote embeds).
	return att.Size > 0
}

func downloadAttachment(httpClient *http.Client, url string, maxBytes int) []byte {
	resp, err := httpClient.Get(url)
	if err != nil {
		logError("download attachment", err, "url", url)
		return nil
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		logError("download attachment (bad status)", nil,
			"url", url, "status", resp.StatusCode)
		return nil
	}

	bodySize := resp.ContentLength
	if bodySize > int64(maxBytes) {
		logError("download skipped (too large)", nil,
			"url", url, "size", bodySize)
		return nil
	}

	data, err := io.ReadAll(io.LimitReader(resp.Body, int64(maxBytes)+1))
	if err != nil {
		logError("read attachment body", err, "url", url)
		return nil
	}

	if int64(len(data)) > int64(maxBytes) {
		data = data[:maxBytes]
	}

	return data
}
