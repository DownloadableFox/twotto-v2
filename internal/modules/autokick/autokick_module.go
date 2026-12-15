package autokick

import (
	"time"

	"github.com/DownloadableFox/twotto-v2/internal/api"
	"github.com/DownloadableFox/twotto-v2/internal/modules/core/middlewares"
	"github.com/DownloadableFox/twotto-v2/internal/modules/permissions"
	"github.com/bwmarrin/discordgo"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

var _ api.Module = (*AutokickModule)(nil)

// AutokickModule provides voice-chat timeout functionality.
type AutokickModule struct {
	Logger zerolog.Logger
	DB     *gorm.DB
	Client *discordgo.Session
}

func NewAutokickModule(parent zerolog.Logger, db *gorm.DB, client *discordgo.Session) *AutokickModule {
	return &AutokickModule{
		Logger: parent.With().Str("module", "autokick").Logger(),
		DB:     db,
		Client: client,
	}
}

func (m *AutokickModule) Events() ([]api.EventStack, error) {
	service := NewService(m.Logger, m.Client)

	return []api.EventStack{
		api.CompileEvent(
			NewAutokickVoiceStateEvent(m.Logger, service),
		),
	}, nil
}

func (m *AutokickModule) Commands() ([]api.CommandStack, error) {
	service := NewService(m.Logger, m.Client)
	durationDefault := 15 * time.Minute

	repo := permissions.NewPermissionRepository(m.DB)
	permService := permissions.NewPermissionService(repo)

	cmdMiddlewares := []api.CommandMiddleware{
		middlewares.NewRecoverMiddleware(m.Logger),
		permissions.NewPermissionMiddleware(m.Logger, permService),
	}

	return []api.CommandStack{
		// /autokick schedule/cancel — open to everyone
		api.CompileCommand(
			NewAutokickCommand(service, m.Logger, durationDefault),
			cmdMiddlewares...,
		),
		// /kick <user> [duration] — gated behind autokick.kick permission
		api.CompileCommand(
			NewKickCommand(service, m.Logger, durationDefault),
			cmdMiddlewares...,
		),
	}, nil
}

func (m *AutokickModule) Tasks() ([]api.TaskStack, error) {
	return []api.TaskStack{}, nil
}
