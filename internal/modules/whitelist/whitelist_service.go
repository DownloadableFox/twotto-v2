package whitelist

import (
	"context"
)

// WhitelistUserStore provides persistence for whitelist user entries.
type WhitelistUserStore interface {
	Create(ctx context.Context, guildID, userID string) error
	Delete(ctx context.Context, guildID, userID string) error
	ListByGuild(ctx context.Context, guildID string) ([]string, error)
	Exists(ctx context.Context, guildID, userID string) (bool, error)
	ClearByGuild(ctx context.Context, guildID string) error
}

// WhitelistSettingsStore provides persistence for per-guild settings.
type WhitelistSettingsStore interface {
	GetOrCreate(ctx context.Context, guildID string) (*WhitelistSettings, error)
	SetEnabled(ctx context.Context, guildID string, enabled bool) error
	SetDefaultRole(ctx context.Context, guildID, roleID string) error
	SetRemoveOnBan(ctx context.Context, guildID string, removeOnBan bool) error
}

// Service exposes the business logic for the whitelist module.
type Service struct {
	users    WhitelistUserStore
	settings WhitelistSettingsStore
}

func NewService(users WhitelistUserStore, settings WhitelistSettingsStore) *Service {
	return &Service{
		users:    users,
		settings: settings,
	}
}

func (s *Service) Add(ctx context.Context, guildID, userID string) error {
	return s.users.Create(ctx, guildID, userID)
}

func (s *Service) Remove(ctx context.Context, guildID, userID string) error {
	return s.users.Delete(ctx, guildID, userID)
}

func IsWhitelisted(ctx context.Context, store WhitelistUserStore, guildID, userID string) bool {
	exists, err := store.Exists(ctx, guildID, userID)
	if err != nil {
		return false
	}
	return exists
}

func (s *Service) List(ctx context.Context, guildID string) ([]string, error) {
	return s.users.ListByGuild(ctx, guildID)
}

func (s *Service) Clear(ctx context.Context, guildID string) error {
	return s.users.ClearByGuild(ctx, guildID)
}

func (s *Service) GetDefaultRole(ctx context.Context, guildID string) string {
	settings, err := s.settings.GetOrCreate(ctx, guildID)
	if err != nil {
		return ""
	}
	return settings.DefaultRole
}

func (s *Service) SetDefaultRole(ctx context.Context, guildID, roleID string) error {
	return s.settings.SetDefaultRole(ctx, guildID, roleID)
}

func (s *Service) IsEnabled(ctx context.Context, guildID string) bool {
	settings, err := s.settings.GetOrCreate(ctx, guildID)
	if err != nil {
		return false
	}
	return settings.Enabled
}

func (s *Service) Enable(ctx context.Context, guildID string) error {
	return s.settings.SetEnabled(ctx, guildID, true)
}

func (s *Service) Disable(ctx context.Context, guildID string) error {
	return s.settings.SetEnabled(ctx, guildID, false)
}

func (s *Service) IsRemoveOnBan(ctx context.Context, guildID string) bool {
	settings, err := s.settings.GetOrCreate(ctx, guildID)
	if err != nil {
		return false
	}
	return settings.RemoveOnBan
}

func (s *Service) SetRemoveOnBan(ctx context.Context, guildID string, removeOnBan bool) error {
	return s.settings.SetRemoveOnBan(ctx, guildID, removeOnBan)
}
