package whitelist

import (
	"gorm.io/gorm"
)

// WhitelistSettings represents per-guild configuration for the whitelist module.
type WhitelistSettings struct {
	gorm.Model
	GuildID      string `gorm:"size:20;not null;uniqueIndex"`
	DefaultRole  string `gorm:"size:20"`
	RemoveOnBan  bool   `gorm:"not null;default:false"`
	Enabled      bool   `gorm:"not null;default:false"`
}

func (WhitelistSettings) TableName() string {
	return "whitelist_settings"
}
