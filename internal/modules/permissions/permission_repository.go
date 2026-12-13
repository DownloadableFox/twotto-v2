package permissions

import (
	"context"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type PermissionRepository struct {
	db *gorm.DB
}

func NewPermissionRepository(db *gorm.DB) *PermissionRepository {
	return &PermissionRepository{db: db}
}

func (r *PermissionRepository) Create(ctx context.Context, p *Permission) error {
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(p).Error
}

func (r *PermissionRepository) Delete(ctx context.Context, guildID, roleID, perm string) error {
	return r.db.WithContext(ctx).Unscoped().
		Where("guild_id = ? AND role_id = ? AND permission = ?", guildID, roleID, perm).
		Delete(&Permission{}).Error
}

func (r *PermissionRepository) ListByRole(ctx context.Context, guildID, roleID string) ([]Permission, error) {
	var out []Permission
	err := r.db.WithContext(ctx).
		Where("guild_id = ? AND role_id = ?", guildID, roleID).
		Order("permission").
		Find(&out).Error

	return out, err
}

func (r *PermissionRepository) Exists(ctx context.Context, guildID string, roleIDs, perms []string) (bool, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&Permission{}).
		Where("guild_id = ? AND role_id IN ? AND permission IN ?", guildID, roleIDs, perms).
		Limit(1).
		Count(&n).Error

	return n > 0, err
}
