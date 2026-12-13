package ledger

import (
	"context"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// SettingsRepo handles persistence of per-guild ledger settings.
type SettingsRepo struct {
	db *gorm.DB
}

func NewSettingsRepo(db *gorm.DB) *SettingsRepo { return &SettingsRepo{db: db} }

// GetOrCreate returns existing settings for the guild, creating defaults first if missing.
func (r *SettingsRepo) GetOrCreate(ctx context.Context, guildID string) (*Settings, error) {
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
func (r *SettingsRepo) UpdateFlags(ctx context.Context, guildID string, enabled bool, logChannel string) error {
	return r.db.WithContext(ctx).Model(&Settings{}).Where("guild_id = ?", guildID).
		Updates(map[string]interface{}{"enabled": enabled, "log_channel": logChannel}).Error
}

// EnabledOnly updates only the Enabled flag.
func (r *SettingsRepo) EnabledOnly(ctx context.Context, guildID string, enabled bool) error {
	return r.db.WithContext(ctx).Model(&Settings{}).Where("guild_id = ?", guildID).
		Update("enabled", enabled).Error
}

// LogChannelOnly updates only the LogChannel field.
func (r *SettingsRepo) LogChannelOnly(ctx context.Context, guildID string, logChannel string) error {
	return r.db.WithContext(ctx).Model(&Settings{}).Where("guild_id = ?", guildID).
		Update("log_channel", logChannel).Error
}

func isNotFound(err error) bool { return err == gorm.ErrRecordNotFound }

// ──────────────────────────────────────────

// MsgRepo handles persistence of message records.
type MsgRepo struct {
	db *gorm.DB
}

func NewMsgRepo(db *gorm.DB) *MsgRepo { return &MsgRepo{db: db} }

// Upsert creates a new record or sets IsDeleted/IsEdited on update.
func (r *MsgRepo) Upsert(ctx context.Context, msg *Message) error {
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "message_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"is_deleted", "is_edited"}),
	}).Create(msg).Error
}

// MarkAsEdited marks a message as edited.
func (r *MsgRepo) MarkAsEdited(ctx context.Context, messageID string) error {
	return r.db.WithContext(ctx).Model(&Message{}).Where("message_id = ?", messageID).
		Update("is_edited", true).Error
}

// MarkAsDeleted marks a message as deleted without changing is_edited.
func (r *MsgRepo) MarkAsDeleted(ctx context.Context, messageID string) error {
	return r.db.WithContext(ctx).Model(&Message{}).Where("message_id = ?", messageID).
		Update("is_deleted", true).Error
}

// Record counts messages matching the filter in the given guild.
func (r *MsgRepo) RecordCount(ctx context.Context, guildID string) (int64, error) {
	var count int64
	q := r.db.WithContext(ctx).Model(&Message{}).Where("guild_id = ? AND is_deleted = false", guildID)
	return count, q.Count(&count).Error
}

// LastMessage retrieves the most recently-created message record for a guild.
func (r *MsgRepo) LastMessage(ctx context.Context, guildID string) (*Message, error) {
	var m Message
	err := r.db.WithContext(ctx).Where("guild_id = ? AND is_deleted = false", guildID).
		Order("created_at DESC").First(&m).Error
	if err != nil {
		return nil, err
	}
	return &m, nil
}

// DeleteExpired removes a single logged message along with its content rows.
func (r *MsgRepo) DeleteExpired(ctx context.Context, messageID string) error {
	return r.db.WithContext(ctx).Where("message_id = ?", messageID).Delete(&Message{}).Error
}

// ExpiredIDs returns message IDs older than cutoff for soft-delete pruning.
func (r *MsgRepo) ExpiredIDs(ctx context.Context, guildID string, cutoff int) ([]string, error) {
	var ids []string
	if err := r.db.WithContext(ctx).Model(&Message{}).Where(
		"guild_id = ? AND created_at < ?", guildID, cutoff,
	).Pluck("message_id", &ids).Error; err != nil {
		return nil, err
	}
	return ids, nil
}

// ActiveRange returns min/max created_at values for active messages (Unix timestamps).
func (r *MsgRepo) ActiveRange(ctx context.Context, guildID string) (minTime, maxTime int64, err error) {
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

// ──────────────────────────────────────────

// ContentRepo handles persistence of message content snapshots.
type ContentRepo struct {
	db *gorm.DB
}

func NewContentRepo(db *gorm.DB) *ContentRepo { return &ContentRepo{db: db} }

// Append stores a content snapshot linked to a message.
func (r *ContentRepo) Append(ctx context.Context, msgID, text string) error {
	c := Content{MessageID: msgID, Text: text}
	return r.db.WithContext(ctx).Create(&c).Error
}

// Latest returns the most recent content entry for the given message.
func (r *ContentRepo) Latest(ctx context.Context, msgID string) (*Content, error) {
	var c Content
	if err := r.db.WithContext(ctx).Where("message_id = ?", msgID).
		Order("id DESC").First(&c).Error; err != nil {
		return nil, err
	}
	return &c, nil
}

// ByID retrieves a single content entry by primary key.
func (r *ContentRepo) ByID(ctx context.Context, id uint) (*Content, error) {
	var c Content
	if err := r.db.WithContext(ctx).First(&c, id).Error; err != nil {
		return nil, err
	}
	return &c, nil
}

// RemoveByMessage deletes all content entries belonging to a message.
func (r *ContentRepo) RemoveByMessage(ctx context.Context, msgID string) error {
	return r.db.WithContext(ctx).Where("message_id = ?", msgID).Delete(&Content{}).Error
}

// TotalByGuild counts content rows across all messages in the guild.
func (r *ContentRepo) TotalByGuild(ctx context.Context, guildID string) (int64, error) {
	var count int64
	return count, r.db.WithContext(ctx).Model(&Content{}).
		Joins("JOIN ledger_messages ON ledger_messages.message_id = ledger_contents.message_id").
		Where("ledger_messages.guild_id = ? AND ledger_messages.is_deleted = false", guildID).
		Count(&count).Error
}

// RangeByGuild returns min/max created_at values for content rows in a guild.
func (r *ContentRepo) RangeByGuild(ctx context.Context, guildID string) (minTime, maxTime int64, err error) {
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

// ──────────────────────────────────────────

// AttachmentRepo handles persistence of message attachments (files/images).
type AttachmentRepo struct {
	db *gorm.DB
}

func NewAttachmentRepo(db *gorm.DB) *AttachmentRepo { return &AttachmentRepo{db: db} }

// Append stores a single attachment's metadata and binary blob.
func (r *AttachmentRepo) Append(ctx context.Context, att *Attachment) error {
	return r.db.WithContext(ctx).Create(att).Error
}

// ByMessage returns all attachments linked to a message.
func (r *AttachmentRepo) ByMessage(ctx context.Context, msgID string) ([]*Attachment, error) {
	var list []*Attachment
	if err := r.db.WithContext(ctx).Where("message_id = ?", msgID).Order("id ASC").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

// RemoveByMessage deletes all attachments belonging to a message.
func (r *AttachmentRepo) RemoveByMessage(ctx context.Context, msgID string) error {
	return r.db.WithContext(ctx).Where("message_id = ?", msgID).Delete(&Attachment{}).Error
}
