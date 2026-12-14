package ledger

import (
	"context"
	"time"

	"gorm.io/gorm"
)

// LedgerSettingsRepo handles persistence of per-guild ledger settings.
type LedgerSettingsRepo struct {
	db *gorm.DB
}

func NewSettingsRepo(db *gorm.DB) *LedgerSettingsRepo { return &LedgerSettingsRepo{db: db} }

// GetOrCreate returns existing settings for the guild, creating defaults first if missing.
func (r *LedgerSettingsRepo) GetOrCreate(ctx context.Context, guildID string) (*Settings, error) {
	var s Settings
	if err := r.db.WithContext(ctx).Where("guild_id = ?", guildID).First(&s).Error; err != nil {
		if !isNotFound(err) {
			return nil, err
		}
		s = Settings{GuildID: guildID}
		if err := r.db.WithContext(ctx).Create(&s).Error; err != nil {
			return nil, err
		}
	}
	return &s, nil
}

// UpdateFlags atomically sets Enabled and LogChannel.
func (r *LedgerSettingsRepo) UpdateFlags(ctx context.Context, guildID string, enabled bool, logChannel string) error {
	return r.db.WithContext(ctx).Model(&Settings{}).Where("guild_id = ?", guildID).
		Updates(map[string]interface{}{"enabled": enabled, "log_channel": logChannel}).Error
}

// EnabledOnly updates only the Enabled flag.
func (r *LedgerSettingsRepo) EnabledOnly(ctx context.Context, guildID string, enabled bool) error {
	return r.db.WithContext(ctx).Model(&Settings{}).Where("guild_id = ?", guildID).
		Update("enabled", enabled).Error
}

// LogChannelOnly updates only the LogChannel field.
func (r *LedgerSettingsRepo) LogChannelOnly(ctx context.Context, guildID string, logChannel string) error {
	return r.db.WithContext(ctx).Model(&Settings{}).Where("guild_id = ?", guildID).
		Update("log_channel", logChannel).Error
}

func isNotFound(err error) bool { return err == gorm.ErrRecordNotFound }

// LedgerMsgRepo handles persistence of message records.
type LedgerMsgRepo struct {
	db *gorm.DB
}

func NewMsgRepo(db *gorm.DB) *LedgerMsgRepo { return &LedgerMsgRepo{db: db} }

// CreateMessage inserts a new message record. If the message already exists,
// it upserts the flags (is_deleted / is_edited).
func (r *LedgerMsgRepo) CreateMessage(ctx context.Context, msg *Message) error {
	var existing Message
	db := r.db.WithContext(ctx).Where("message_id = ?", msg.MessageID).First(&existing)
	if db.Error == nil {
		// Already tracked – just set flags if we're marking it as deleted or edited.
		return r.db.WithContext(ctx).Model(&Message{}).Where("message_id = ?", msg.MessageID).Updates(
			map[string]interface{}{
				"is_deleted": msg.IsDeleted,
				"is_edited":  msg.IsEdited,
			},
		).Error
	}
	if !isNotFound(db.Error) {
		return db.Error
	}
	// New message – insert it.
	return r.db.WithContext(ctx).Create(msg).Error
}

// UpdateMessageFlags atomically sets IsDeleted and/or IsEdited.
func (r *LedgerMsgRepo) UpdateMessageFlags(ctx context.Context, messageID string, isDeleted, isEdited bool) error {
	updates := map[string]interface{}{}
	if isDeleted {
		updates["is_deleted"] = true
	}
	if isEdited {
		updates["is_edited"] = true
	}
	return r.db.WithContext(ctx).Model(&Message{}).Where("message_id = ?", messageID).Updates(updates).Error
}

// GetMessage retrieves a message record by its ID.
func (r *LedgerMsgRepo) GetMessage(ctx context.Context, messageID string) (*Message, error) {
	var m Message
	err := r.db.WithContext(ctx).Where("message_id = ?", messageID).First(&m).Error
	return &m, err
}

// MarkAsEdited marks a message as edited.
func (r *LedgerMsgRepo) MarkAsEdited(ctx context.Context, messageID string) error {
	return r.db.WithContext(ctx).Model(&Message{}).Where("message_id = ?", messageID).
		Update("is_edited", true).Error
}

// MarkAsDeleted marks a message as deleted without changing is_edited.
func (r *LedgerMsgRepo) MarkAsDeleted(ctx context.Context, messageID string) error {
	return r.db.WithContext(ctx).Model(&Message{}).Where("message_id = ?", messageID).
		Update("is_deleted", true).Error
}

// Record counts messages matching the filter in the given guild.
func (r *LedgerMsgRepo) RecordCount(ctx context.Context, guildID string) (int64, error) {
	var count int64
	q := r.db.WithContext(ctx).Model(&Message{}).Where("guild_id = ? AND is_deleted = false", guildID)
	return count, q.Count(&count).Error
}

// LastMessage retrieves the most recently-created message record for a guild.
func (r *LedgerMsgRepo) LastMessage(ctx context.Context, guildID string) (*Message, error) {
	var m Message
	err := r.db.WithContext(ctx).Where("guild_id = ? AND is_deleted = false", guildID).
		Order("created_at DESC").First(&m).Error
	if err != nil {
		return nil, err
	}
	return &m, nil
}

// DeleteExpired removes a single logged message along with its content rows.
func (r *LedgerMsgRepo) DeleteExpired(ctx context.Context, messageID string) error {
	return r.db.WithContext(ctx).Where("message_id = ?", messageID).Delete(&Message{}).Error
}

// ExpiredIDs returns message IDs older than cutoff for soft-delete pruning.
func (r *LedgerMsgRepo) ExpiredIDs(ctx context.Context, guildID string, cutoff int) ([]string, error) {
	var ids []string
	if err := r.db.WithContext(ctx).Model(&Message{}).Where(
		"guild_id = ? AND created_at < ?", guildID, cutoff,
	).Pluck("message_id", &ids).Error; err != nil {
		return nil, err
	}
	return ids, nil
}

// ActiveRange returns min/max created_at values for active messages (Unix timestamps).
func (r *LedgerMsgRepo) ActiveRange(ctx context.Context, guildID string) (minTime, maxTime int64, err error) {
	var result struct{ Min, Max string }
	if e := r.db.WithContext(ctx).Model(&Message{}).
		Select("MIN(created_at) AS min, MAX(created_at) AS max").
		Where("guild_id = ?", guildID).First(&result).Error; e != nil {
		return 0, 0, e
	}
	if result.Min != "" {
		minTime, _ = parseUnix(result.Min)
	}
	if result.Max != "" {
		maxTime, _ = parseUnix(result.Max)
	}
	return minTime, maxTime, nil
}

func parseUnix(s string) (int64, error) {
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		return 0, err
	}
	return t.Unix(), nil
}

// LedgerContentRepo handles persistence of message content snapshots.
type LedgerContentRepo struct {
	db *gorm.DB
}

func NewContentRepo(db *gorm.DB) *LedgerContentRepo { return &LedgerContentRepo{db: db} }

// Append stores a content snapshot linked to a message.
func (r *LedgerContentRepo) Append(ctx context.Context, msgID, text string) error {
	c := Content{MessageID: msgID, Text: text}
	return r.db.WithContext(ctx).Create(&c).Error
}

// Latest returns the most recent content entry for the given message.
func (r *LedgerContentRepo) Latest(ctx context.Context, msgID string) (*Content, error) {
	var c Content
	if err := r.db.WithContext(ctx).Where("message_id = ?", msgID).
		Order("id DESC").First(&c).Error; err != nil {
		return nil, err
	}
	return &c, nil
}

// ByID retrieves a single content entry by primary key.
func (r *LedgerContentRepo) ByID(ctx context.Context, id uint) (*Content, error) {
	var c Content
	if err := r.db.WithContext(ctx).First(&c, id).Error; err != nil {
		return nil, err
	}
	return &c, nil
}

// RemoveByMessage deletes all content entries belonging to a message.
func (r *LedgerContentRepo) RemoveByMessage(ctx context.Context, msgID string) error {
	return r.db.WithContext(ctx).Where("message_id = ?", msgID).Delete(&Content{}).Error
}

// TotalByGuild counts content rows across all messages in the guild.
func (r *LedgerContentRepo) TotalByGuild(ctx context.Context, guildID string) (int64, error) {
	var count int64
	return count, r.db.WithContext(ctx).Model(&Content{}).
		Joins("JOIN ledger_messages ON ledger_messages.message_id = ledger_contents.message_id").
		Where("ledger_messages.guild_id = ? AND ledger_messages.is_deleted = false", guildID).
		Count(&count).Error
}

// RangeByGuild returns min/max created_at values for content rows in a guild.
func (r *LedgerContentRepo) RangeByGuild(ctx context.Context, guildID string) (minTime, maxTime int64, err error) {
	var result struct{ Min, Max string }
	if e := r.db.WithContext(ctx).Model(&Content{}).
		Select("MIN(created_at) AS min, MAX(created_at) AS max").
		Joins("JOIN ledger_messages ON ledger_messages.message_id = ledger_contents.message_id").
		Where("ledger_messages.guild_id = ?", guildID).
		First(&result).Error; e != nil {
		return 0, 0, e
	}
	if result.Min != "" {
		minTime, _ = parseUnix(result.Min)
	}
	if result.Max != "" {
		maxTime, _ = parseUnix(result.Max)
	}
	return minTime, maxTime, nil
}

// LedgerAttachmentRepo handles persistence of message attachments (files/images).
type LedgerAttachmentRepo struct {
	db *gorm.DB
}

func NewAttachmentRepo(db *gorm.DB) *LedgerAttachmentRepo { return &LedgerAttachmentRepo{db: db} }

// Append stores a single attachment's metadata and binary blob.
func (r *LedgerAttachmentRepo) Append(ctx context.Context, att *Attachment) error {
	return r.db.WithContext(ctx).Create(att).Error
}

// ByMessage returns all attachments linked to a message.
func (r *LedgerAttachmentRepo) ByMessage(ctx context.Context, msgID string) ([]*Attachment, error) {
	var list []*Attachment
	if err := r.db.WithContext(ctx).Where("message_id = ?", msgID).Order("id ASC").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

// RemoveByMessage deletes all attachments belonging to a message.
func (r *LedgerAttachmentRepo) RemoveByMessage(ctx context.Context, msgID string) error {
	return r.db.WithContext(ctx).Where("message_id = ?", msgID).Delete(&Attachment{}).Error
}
