package reaction_roles

import "gorm.io/gorm"

// ReactionRole links an emoji to a role within a guild.
type ReactionRole struct {
	gorm.Model
	GuildID string `validate:"required,number,min=17,max=20" gorm:"size:20;not null;index:idx_guild_emoji,priority:1"`
	Emoji   string `validate:"required,max=64"         gorm:"size:64;not null;index:idx_guild_emoji,priority:2"`
	RoleID  string `validate:"required,number,min=17,max=20" gorm:"size:20;not null"`
}
