package ledger

import (
	"gorm.io/gorm"
)

// Settings tracks per-guild ledger configuration.
type Settings struct {
	gorm.Model
	GuildID    string `gorm:"size:20;not null;uniqueIndex"`
	Enabled    bool   `gorm:"default:false"`
	LogChannel string `gorm:"size:20;index"`
}

func (*Settings) TableName() string { return "ledger_settings" }

// Message tracks a Discord message in the ledger.
type Message struct {
	gorm.Model
	MessageID string `gorm:"size:20;not null;uniqueIndex:idx_msg_unique,guild:priority:1"`
	GuildID   string `gorm:"size:20;index;uniqueIndex:idx_msg_unique,guild:priority:1"`
	ChannelID string `gorm:"size:20;index"`
	UserID    string `gorm:"size:20;index"`
	IsDeleted bool   `gorm:"default:false;index"`
	IsEdited  bool   `gorm:"default:false"`
}

func (*Message) TableName() string { return "ledger_messages" }

// Content stores snapshots of message body text. A new row is created for every
// edit so that full history is preserved.
type Content struct {
	gorm.Model
	MessageID string `gorm:"size:20;not null;index:idx_content_msg,priority:1"`
	Text      string `gorm:"type:text"`
}

func (*Content) TableName() string { return "ledger_contents" }

// Attachment stores metadata and binary content for file uploads.
type Attachment struct {
	gorm.Model
	MessageID   string `gorm:"size:20;not null;index:idx_att_msg,priority:1"`
	URL         string `gorm:"size:512"`
	Filename    string `gorm:"size:255"`
	Size        int64  `gorm:"default:0"`
	ContentType string `gorm:"size:128"`
	Blob        []byte `gorm:"type:blob"`
}

func (*Attachment) TableName() string { return "ledger_attachments" }
