package permissions

import (
	"github.com/DownloadableFox/twotto-v2/internal/api"
	"github.com/DownloadableFox/twotto-v2/internal/modules/core/middlewares"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

var _ api.Module = (*PermissionsModule)(nil)

type PermissionsModule struct {
	Logger zerolog.Logger
	DB     *gorm.DB
}

func NewPermissionsModule(parent zerolog.Logger, db *gorm.DB) *PermissionsModule {
	return &PermissionsModule{
		Logger: parent.With().Str("module", "permissions").Logger(),
		DB:     db,
	}
}

func (m *PermissionsModule) Events() ([]api.EventStack, error) {
	return []api.EventStack{}, nil
}

func (m *PermissionsModule) Commands() ([]api.CommandStack, error) {
	middlewares := []api.CommandMiddleware{
		middlewares.NewRecoverMiddleware(m.Logger),
	}

	repo := NewPermissionRepository(m.DB)
	service := NewPermissionService(repo)

	if err := m.DB.AutoMigrate(&Permission{}); err != nil {
		return nil, err
	}

	cmdMiddlewares := []api.CommandMiddleware{
		middlewares[0],
		NewPermissionMiddleware(m.Logger, service),
	}

	return []api.CommandStack{
		api.CompileCommand(
			NewPermissionCommand(service, m.Logger),
			cmdMiddlewares...,
		),
	}, nil
}

func (m *PermissionsModule) Tasks() ([]api.TaskStack, error) {
	return []api.TaskStack{}, nil
}
