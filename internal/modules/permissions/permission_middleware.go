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
			return next(c, s, i)
		}

		userID := ""
		if i.User != nil {
			userID = i.User.ID
		} else if i.Member != nil {
			userID = i.Member.User.ID
		}

		// Guard against nil member (e.g., DM usage or missing GuildMembers intent)
		if i.Member == nil {
			p.logger.Debug().Str("user_id", userID).Str("command", command.Data().Name).Msg("Member is nil, denying command")
			errEmbed := &discordgo.MessageEmbed{
				Title:       "Unauthorized!",
				Color:       api.ColorError,
				Description: "You don't have permission to use this command.\nPlease notify <@556132236697665547> if you believe this is a mistake.",
			}
			response := &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Flags:  discordgo.MessageFlagsEphemeral,
					Embeds: []*discordgo.MessageEmbed{errEmbed},
				},
			}

			if err := s.InteractionRespond(i.Interaction, response); err != nil {
				p.logger.Error().Err(err).Msg("Failed to respond to interaction")
			}

			return nil
		}

		roles := i.Member.Roles

		// If the member is an admin, they basically skip all permission checks
		for _, roleID := range roles {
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
			hasPermission, err := p.service.Has(c, i.GuildID, roles, permission)
			if err != nil {
				p.logger.Error().Err(err).Str("user_id", userID).Msg("Failed to check permission")
				continue
			}

			if !hasPermission {
				p.logger.Debug().Str("user_id", userID).Str("command", command.Data().Name).Str("perm", permission).Msg("User missing required permission")
				errEmbed := &discordgo.MessageEmbed{
					Title:       "Unauthorized!",
					Color:       api.ColorError,
					Description: fmt.Sprintf("You don't have the required permission `%s`.\nPlease notify <@556132236697665547> if you believe this is a mistake.", permission),
				}
				response := &discordgo.InteractionResponse{
					Type: discordgo.InteractionResponseChannelMessageWithSource,
					Data: &discordgo.InteractionResponseData{
						Flags:  discordgo.MessageFlagsEphemeral,
						Embeds: []*discordgo.MessageEmbed{errEmbed},
					},
				}

				if rerr := s.InteractionRespond(i.Interaction, response); rerr != nil {
					p.logger.Error().Err(rerr).Msg("Failed to respond to interaction")
				}

				return nil
			}
		}

		return next(c, s, i)
	}
}
