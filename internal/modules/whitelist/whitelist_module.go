package whitelist

import (
	"github.com/DownloadableFox/twotto-v2/internal/api"
	"github.com/DownloadableFox/twotto-v2/internal/modules/core/middlewares"
	"github.com/DownloadableFox/twotto-v2/internal/modules/permissions"
	"github.com/bwmarrin/discordgo"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

var _ api.Module = (*WhitelistModule)(nil)

// WhitelistModule is the module factory for the whitelist feature.
type WhitelistModule struct {
	Logger zerolog.Logger
	DB     *gorm.DB
	Client *discordgo.Session
}

func NewWhitelistModule(parent zerolog.Logger, db *gorm.DB, client *discordgo.Session) *WhitelistModule {
	return &WhitelistModule{
		Logger: parent.With().Str("module", "whitelist").Logger(),
		DB:     db,
		Client: client,
	}
}

func (m *WhitelistModule) Events() ([]api.EventStack, error) {
	userRepo := NewWhitelistUserRepository(m.DB)
	settingsRepo := NewWhitelistSettingsRepository(m.DB)
	service := NewService(userRepo, settingsRepo)

	events := []api.EventStack{
		api.CompileEvent(
			NewGuildMemberAddEvent(m.Logger, m.Client, service),
		),
		api.CompileEvent(
			NewGuildBanAddEvent(m.Logger, service),
		),
	}
	return events, nil
}

func (m *WhitelistModule) Commands() ([]api.CommandStack, error) {
	userRepo := NewWhitelistUserRepository(m.DB)
	settingsRepo := NewWhitelistSettingsRepository(m.DB)
	service := NewService(userRepo, settingsRepo)

	if err := m.DB.AutoMigrate(&WhitelistUser{}, &WhitelistSettings{}); err != nil {
		return nil, err
	}

	cmdMiddlewares := []api.CommandMiddleware{
		middlewares.NewRecoverMiddleware(m.Logger),
		permissions.NewPermissionMiddleware(m.Logger, permissions.NewPermissionService(permissions.NewPermissionRepository(m.DB))),
	}

	return []api.CommandStack{
		api.CompileCommand(
			NewWhitelistCommand(service, m.Logger),
			cmdMiddlewares...,
		),
	}, nil
}

func (m *WhitelistModule) Tasks() ([]api.TaskStack, error) {
	return []api.TaskStack{}, nil
}
