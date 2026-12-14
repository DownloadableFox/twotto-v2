package reaction_roles

import (
	"context"

	"gorm.io/gorm"
)

type ReactionRoleRepository struct {
	db *gorm.DB
}

func NewReactionRoleRepository(db *gorm.DB) *ReactionRoleRepository {
	return &ReactionRoleRepository{db: db}
}

func (r *ReactionRoleRepository) Create(ctx context.Context, rr *ReactionRole) error {
	return r.db.WithContext(ctx).Create(rr).Error
}

func (r *ReactionRoleRepository) DeleteByID(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&ReactionRole{}, id).Error
}

func (r *ReactionRoleRepository) ByEmoji(ctx context.Context, guildID, emoji string) ([]ReactionRole, error) {
	var out []ReactionRole
	err := r.db.WithContext(ctx).
		Where("guild_id = ? AND emoji = ?", guildID, emoji).
		Order("created_at ASC").
		Find(&out).Error
	return out, err
}

func (r *ReactionRoleRepository) AllByGuild(ctx context.Context, guildID string) ([]ReactionRole, error) {
	var out []ReactionRole
	err := r.db.WithContext(ctx).
		Where("guild_id = ?", guildID).
		Order("created_at ASC").
		Find(&out).Error
	return out, err
}

func (r *ReactionRoleRepository) ExistsForEmojiAndRole(ctx context.Context, guildID, emoji, roleID string) (bool, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&ReactionRole{}).
		Where("guild_id = ? AND emoji = ? AND role_id = ?", guildID, emoji, roleID).
		Limit(1).Count(&n).Error
	return n > 0, err
}

func (r *ReactionRoleRepository) ClearGuild(ctx context.Context, guildID string) error {
	return r.db.WithContext(ctx).Where("guild_id = ?", guildID).Delete(&ReactionRole{}).Error
}
