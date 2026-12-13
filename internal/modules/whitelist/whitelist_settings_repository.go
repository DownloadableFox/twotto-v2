package whitelist

import (
	"context"

	"gorm.io/gorm"
)

// WhitelistSettingsRepository handles persistence of per-guild whitelist configuration.
type WhitelistSettingsRepository struct {
	db *gorm.DB
}

func NewWhitelistSettingsRepository(db *gorm.DB) *WhitelistSettingsRepository {
	return &WhitelistSettingsRepository{db: db}
}

func (r *WhitelistSettingsRepository) GetOrCreate(ctx context.Context, guildID string) (*WhitelistSettings, error) {
	var s WhitelistSettings
	err := r.db.WithContext(ctx).
		Where("guild_id = ?", guildID).
		First(&s).Error
	if err == gorm.ErrRecordNotFound {
		s = WhitelistSettings{GuildID: guildID}
		if err := r.db.WithContext(ctx).Create(&s).Error; err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *WhitelistSettingsRepository) SetEnabled(ctx context.Context, guildID string, enabled bool) error {
	return r.db.WithContext(ctx).Model(&WhitelistSettings{}).
		Where("guild_id = ?", guildID).
		Update("enabled", enabled).Error
}

func (r *WhitelistSettingsRepository) SetDefaultRole(ctx context.Context, guildID, roleID string) error {
	return r.db.WithContext(ctx).Model(&WhitelistSettings{}).
		Where("guild_id = ?", guildID).
		Update("default_role", roleID).Error
}

func (r *WhitelistSettingsRepository) SetRemoveOnBan(ctx context.Context, guildID string, removeOnBan bool) error {
	return r.db.WithContext(ctx).Model(&WhitelistSettings{}).
		Where("guild_id = ?", guildID).
		Update("remove_on_ban", removeOnBan).Error
}
