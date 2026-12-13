package ledger

import (
	"fmt"

	"github.com/DownloadableFox/twotto-v2/internal/api"
	"github.com/bwmarrin/discordgo"
	"github.com/DownloadableFox/twotto-v2/internal/modules/core/middlewares"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

var _ api.Module = (*LedgerModule)(nil)

type LedgerModule struct {
	logger zerolog.Logger
	db     *gorm.DB
	client *discordgo.Session
}

func NewLedgerModule(parent zerolog.Logger, db *gorm.DB, client *discordgo.Session) *LedgerModule {
	return &LedgerModule{
		logger: parent.With().Str("module", "ledger").Logger(),
		db:     db,
		client: client,
	}
}

func (m *LedgerModule) Events() ([]api.EventStack, error) {
	repo := newRepos(m.db)
	service := NewService(repo.settings, repo.messages, repo.contents, repo.attachments, m.client)

	return []api.EventStack{
		api.CompileEvent(NewOnMessageCreateEvent(m.logger, service)),
		api.CompileEvent(NewOnMessageEditEvent(m.logger, service)),
		api.CompileEvent(NewOnMessageDeleteEvent(m.logger, service)),
	}, nil
}

func (m *LedgerModule) Commands() ([]api.CommandStack, error) {
	repo := newRepos(m.db)
	service := NewService(repo.settings, repo.messages, repo.contents, repo.attachments, m.client)

	cmdMiddlewares := []api.CommandMiddleware{middlewares.NewRecoverMiddleware(m.logger)}

	// Auto-migrate models on command init.
	if err := m.db.AutoMigrate(&Settings{}, &Message{}, &Content{}, &Attachment{}); err != nil {
		return nil, fmt.Errorf("auto-migrate: %w", err)
	}

	return []api.CommandStack{
		api.CompileCommand(NewLedgerCommand(service, m.logger), cmdMiddlewares...),
	}, nil
}

func (m *LedgerModule) Tasks() ([]api.TaskStack, error) {
	return []api.TaskStack{}, nil
}
