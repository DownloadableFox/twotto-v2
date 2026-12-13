package permissions

import (
	"github.com/DownloadableFox/twotto-v2/internal/api"
	"github.com/DownloadableFox/twotto-v2/internal/modules/core/middlewares"
	"github.com/rs/zerolog"
)

var _ api.Module = (*PermissionsModule)(nil)

type PermissionsModule struct {
	Logger zerolog.Logger
}

func NewPermissionsModule(parent zerolog.Logger) *PermissionsModule {
	return &PermissionsModule{
		Logger: parent.With().Str("module", "permissions").Logger(),
	}
}

func (m *PermissionsModule) Events() ([]api.EventStack, error) {
	return []api.EventStack{}, nil
}

func (m *PermissionsModule) Commands() ([]api.CommandStack, error) {
	middlewares := []api.CommandMiddleware{
		middlewares.NewRecoverMiddleware(m.Logger),
	}

	return []api.CommandStack{
		api.CompileCommand(
			NewPermissionCommand(m.Logger),
			middlewares...,
		),
	}, nil
}

func (m *PermissionsModule) Tasks() ([]api.TaskStack, error) {
	return []api.TaskStack{}, nil
}
