package reaction_roles

import (
	"fmt"

	"github.com/DownloadableFox/twotto-v2/internal/api"
	"github.com/DownloadableFox/twotto-v2/internal/modules/core/middlewares"
	"github.com/DownloadableFox/twotto-v2/internal/modules/permissions"
	"github.com/bwmarrin/discordgo"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

var _ api.Module = (*ReactionRoleModule)(nil)

// ReactionRoleModule wires together the repository, service, events, and command.
type ReactionRoleModule struct {
	Logger zerolog.Logger
	DB     *gorm.DB
	Client *discordgo.Session
}

func NewReactionRoleModule(parent zerolog.Logger, db *gorm.DB, client *discordgo.Session) *ReactionRoleModule {
	return &ReactionRoleModule{
		Logger: parent.With().Str("module", "reaction_roles").Logger(),
		DB:     db,
		Client: client,
	}
}

func (m *ReactionRoleModule) Events() ([]api.EventStack, error) {
	repo := NewReactionRoleRepository(m.DB)
	service := newService(m.Logger, repo, m.Client)

	events := []api.EventStack{
		api.CompileEvent(NewReactionAddEvent(m.Logger, service)),
		api.CompileEvent(NewReactionRemoveEvent(m.Logger, service)),
	}
	return events, nil
}

func (m *ReactionRoleModule) Commands() ([]api.CommandStack, error) {
	repo := NewReactionRoleRepository(m.DB)

	if err := m.DB.AutoMigrate(&ReactionRole{}); err != nil {
		return nil, fmt.Errorf("auto-migrate failed: %w", err)
	}

	service := newService(m.Logger, repo, m.Client)

	cmdMiddlewares := []api.CommandMiddleware{
		middlewares.NewRecoverMiddleware(m.Logger),
		permissions.NewPermissionMiddleware(m.Logger, permissions.NewPermissionService(permissions.NewPermissionRepository(m.DB))),
	}

	return []api.CommandStack{
		api.CompileCommand(NewSetupCommand(service, m.Logger), cmdMiddlewares...),
	}, nil
}

func (m *ReactionRoleModule) Tasks() ([]api.TaskStack, error) {
	return []api.TaskStack{}, nil
}
