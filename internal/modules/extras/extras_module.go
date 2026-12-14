package extras

import (
	"github.com/DownloadableFox/twotto-v2/internal/api"
	"github.com/DownloadableFox/twotto-v2/internal/modules/core/middlewares"
	extrasPermissions "github.com/DownloadableFox/twotto-v2/internal/modules/permissions"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

var _ api.Module = (*ExtrasModule)(nil)

type ExtrasModule struct {
	Logger zerolog.Logger
	DB     *gorm.DB
}

func NewExtrasModule(parent zerolog.Logger, db *gorm.DB) *ExtrasModule {
	return &ExtrasModule{
		Logger: parent.With().Str("module", "extras").Logger(),
		DB:     db,
	}
}

func (m *ExtrasModule) Events() ([]api.EventStack, error) {
	return []api.EventStack{}, nil
}

func (m *ExtrasModule) Commands() ([]api.CommandStack, error) {
	cmdMiddlewares := []api.CommandMiddleware{
		middlewares.NewRecoverMiddleware(m.Logger),
		extrasPermissions.NewPermissionMiddleware(m.Logger, extrasPermissions.NewPermissionService(extrasPermissions.NewPermissionRepository(m.DB))),
	}

	return []api.CommandStack{
			api.CompileCommand(
				NewSayCommand(m.Logger),
				cmdMiddlewares...,
			),
		}, nil
}

func (m *ExtrasModule) Tasks() ([]api.TaskStack, error) {
	return []api.TaskStack{}, nil
}
