package whitelist

import (
	"context"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// WhitelistUserRepository handles persistence of whitelist user entries.
type WhitelistUserRepository struct {
	db *gorm.DB
}

func NewWhitelistUserRepository(db *gorm.DB) *WhitelistUserRepository {
	return &WhitelistUserRepository{db: db}
}

func (r *WhitelistUserRepository) Create(ctx context.Context, guildID, userID string) error {
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&WhitelistUser{
		GuildID: guildID,
		UserID:  userID,
	}).Error
}

func (r *WhitelistUserRepository) Delete(ctx context.Context, guildID, userID string) error {
	return r.db.WithContext(ctx).Where("guild_id = ? AND user_id = ?", guildID, userID).Delete(&WhitelistUser{}).Error
}

func (r *WhitelistUserRepository) ListByGuild(ctx context.Context, guildID string) ([]string, error) {
	var users []WhitelistUser
	err := r.db.WithContext(ctx).
		Where("guild_id = ?", guildID).
		Order("user_id").
		Find(&users).Error

	userIDs := make([]string, len(users))
	for i, u := range users {
		userIDs[i] = u.UserID
	}
	return userIDs, err
}

func (r *WhitelistUserRepository) Exists(ctx context.Context, guildID, userID string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&WhitelistUser{}).
		Where("guild_id = ? AND user_id = ?", guildID, userID).
		Count(&count).Error
	return count > 0, err
}

func (r *WhitelistUserRepository) ClearByGuild(ctx context.Context, guildID string) error {
	return r.db.WithContext(ctx).Where("guild_id = ?", guildID).Delete(&WhitelistUser{}).Error
}
