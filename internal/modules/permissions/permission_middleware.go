package permissions

import (
	"context"
	"errors"
	"fmt"

	"github.com/DownloadableFox/twotto-v2/internal/api"
	"github.com/bwmarrin/discordgo"
	"github.com/rs/zerolog"
)

var ErrMemberMissingPerms = errors.New("member is missing permissions")

type CommandWithPermissions interface {
	PermissionRequired() []string
}

var _ api.CommandMiddleware = (*PermissionMiddleware)(nil)

type PermissionMiddleware struct {
	logger  zerolog.Logger
	service *PermissionService
}

func NewPermissionMiddleware(parent zerolog.Logger, service *PermissionService) *PermissionMiddleware {
	return &PermissionMiddleware{
		logger:  parent.With().Str("middleware", "permission").Logger(),
		service: service,
	}
}

func (p *PermissionMiddleware) Handle(command api.Command, next api.CommandExecuteFunc) api.CommandExecuteFunc {
	return func(c context.Context, s *discordgo.Session, i *discordgo.InteractionCreate) error {
		commandWithPermissions, ok := command.(CommandWithPermissions)
		if !ok {
			// The command has no specified permissions required
			// therfore we may just skip
			return next(c, s, i)
		}

		// If the member is an admin, they basically skip all permission checks
		for _, roleID := range i.Member.Roles {
			role, err := s.State.Role(i.GuildID, roleID)
			if err != nil {
				return err
			}

			isAdmin := role.Permissions & discordgo.PermissionAdministrator
			if isAdmin > 0 {
				return next(c, s, i)
			}
		}

		// We go over all perms making sure that the user has it :3
		for _, permission := range commandWithPermissions.PermissionRequired() {
			hasPermission, err := p.service.Has(c, i.GuildID, i.Member.Roles, permission)
			if err != nil {
				return err
			}

			if !hasPermission {
				return fmt.Errorf("%w: %q", ErrMemberMissingPerms, permission)
			}
		}

		return next(c, s, i)
	}
}
