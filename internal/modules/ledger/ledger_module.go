package ledger

import (
	"fmt"

	"github.com/DownloadableFox/twotto-v2/internal/api"
	"github.com/DownloadableFox/twotto-v2/internal/modules/core/middlewares"
	"github.com/DownloadableFox/twotto-v2/internal/modules/permissions"
	"github.com/bwmarrin/discordgo"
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
	repo := newLedgerRepos(m.db)
	service := NewService(repo.settings, repo.messages, repo.contents, repo.attachments, m.client)

	return []api.EventStack{
		api.CompileEvent(NewLedgerOnMessageCreateEvent(m.logger, service)),
		api.CompileEvent(NewLedgerOnMessageEditEvent(m.logger, service)),
		api.CompileEvent(NewLedgerOnMessageDeleteEvent(m.logger, service)),
	}, nil
}

func (m *LedgerModule) Commands() ([]api.CommandStack, error) {
	repo := newLedgerRepos(m.db)
	service := NewService(repo.settings, repo.messages, repo.contents, repo.attachments, m.client)

	cmdMiddlewares := []api.CommandMiddleware{
		middlewares.NewRecoverMiddleware(m.logger),
		permissions.NewPermissionMiddleware(m.logger, permissions.NewPermissionService(permissions.NewPermissionRepository(m.db))),
	}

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
