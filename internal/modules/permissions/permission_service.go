package permissions

import (
	"context"
	"slices"
	"strings"
)

type PermissionStore interface {
	Create(ctx context.Context, p *Permission) error
	Delete(ctx context.Context, guildID, roleID, perm string) error
	ListByRole(ctx context.Context, guildID, roleID string) ([]Permission, error)
	Exists(ctx context.Context, guildID string, roleIDs, perms []string) (bool, error)
}

type PermissionService struct {
	store PermissionStore
}

func NewPermissionService(store PermissionStore) *PermissionService {
	return &PermissionService{store: store}
}

func normalize(perm string) string {
	return strings.ToLower(strings.TrimSpace(perm))
}

func candidates(perm string) []string {
	out := []string{perm, "*"}
	for i := strings.LastIndexByte(perm, '.'); i >= 0; i = strings.LastIndexByte(perm[:i], '.') {
		out = append(out, perm[:i]+".*")
	}

	return out
}

func (s *PermissionService) Grant(ctx context.Context, guildID, roleID, perm string) error {
	return s.store.Create(ctx, &Permission{GuildID: guildID, RoleID: roleID, Permission: perm})
}

func (s *PermissionService) Revoke(ctx context.Context, guildID, roleID, perm string) error {
	return s.store.Delete(ctx, guildID, roleID, normalize(perm))
}

func (s *PermissionService) List(ctx context.Context, guildID, roleID string) ([]Permission, error) {
	return s.store.ListByRole(ctx, guildID, roleID)
}

func (s *PermissionService) Has(ctx context.Context, guildID string, roleIDs []string, perm string) (bool, error) {
	roles := slices.Concat(roleIDs, []string{guildID})
	return s.store.Exists(ctx, guildID, roles, candidates(normalize(perm)))
}
