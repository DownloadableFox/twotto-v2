package whitelist

import (
	"gorm.io/gorm"
)

// WhitelistUser represents a single entry in the whitelist.
type WhitelistUser struct {
	gorm.Model
	UserID  string `gorm:"size:20;not null;uniqueIndex:idx_whitelist_user,priority:2"`
	GuildID string `gorm:"size:20;not null;uniqueIndex:idx_whitelist_user,priority:1"`
}

func (WhitelistUser) TableName() string {
	return "whitelist_users"
}
