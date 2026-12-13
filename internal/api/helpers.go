package api

import (
	"fmt"
	"strconv"

	"github.com/bwmarrin/discordgo"
)

// Command data helper errors.
var (
	ErrOptionNotFound       = fmt.Errorf("option not found")
	ErrOptionUnexpectedType = fmt.Errorf("unexpected option type")
)

// GetStringOption extracts a string option value by name.
func GetStringOption(data []*discordgo.ApplicationCommandInteractionDataOption, name string) (string, error) {
	for _, option := range data {
		if option.Name == name {
			if option.Type != discordgo.ApplicationCommandOptionString {
				return "", ErrOptionUnexpectedType
			}
			return option.StringValue(), nil
		}
	}
	return "", ErrOptionNotFound
}

// GetStringDefaultOption extracts a string option value, falling back to def if missing.
func GetStringDefaultOption(data []*discordgo.ApplicationCommandInteractionDataOption, name string, def string) string {
	value, err := GetStringOption(data, name)
	if err != nil {
		return def
	}
	return value
}

// GetIntegerOption extracts an integer option value by name.
func GetIntegerOption(data []*discordgo.ApplicationCommandInteractionDataOption, name string) (int, error) {
	for _, option := range data {
		if option.Name == name {
			if option.Type != discordgo.ApplicationCommandOptionInteger {
				return 0, ErrOptionUnexpectedType
			}
			return int(option.IntValue()), nil
		}
	}
	return 0, ErrOptionNotFound
}

// GetIntegerDefaultOption extracts an integer option value, falling back to def if missing.
func GetIntegerDefaultOption(data []*discordgo.ApplicationCommandInteractionDataOption, name string, def int) int {
	value, err := GetIntegerOption(data, name)
	if err != nil {
		return def
	}
	return value
}

// GetBooleanOption extracts a boolean option value by name.
func GetBooleanOption(data []*discordgo.ApplicationCommandInteractionDataOption, name string) (bool, error) {
	for _, option := range data {
		if option.Name == name {
			if option.Type != discordgo.ApplicationCommandOptionBoolean {
				return false, ErrOptionUnexpectedType
			}
			return option.BoolValue(), nil
		}
	}
	return false, ErrOptionNotFound
}

// GetBooleanDefaultOption extracts a boolean option value, falling back to def if missing.
func GetBooleanDefaultOption(data []*discordgo.ApplicationCommandInteractionDataOption, name string, def bool) bool {
	value, err := GetBooleanOption(data, name)
	if err != nil {
		return def
	}
	return value
}

// normalizeSnowflake converts the raw Value from a Discord command option into
// a canonical snowflake ID string. Discord sends large integers as JSON floats
// which go-encoding decodes to float64, so we handle that case explicitly.
func normalizeSnowflake(val any) string {
	switch v := val.(type) {
	case string:
		return v
	case float64:
		return strconv.FormatFloat(v, 'f', 0, 64)
	default:
		return fmt.Sprintf("%v", val)
	}
}

// findKey tries to locate a key in m whose effective snowflake representation
// matches normStr. Returns the original key if found, otherwise "".
func findKey(m map[string]struct{}, normStr string) string {
	for k := range m {
		if normalizeSnowflake(k) == normStr {
			return k
		}
	}
	return ""
}

// resolveUserID looks up a user ID in the interaction's Resolved.Users map,
// matching against the given option's raw value after normalization. Returns
// the resolved ID or empty string on miss.
func resolveUserID(opt *discordgo.ApplicationCommandInteractionDataOption, cmdData *discordgo.ApplicationCommandInteractionData) string {
	target := normalizeSnowflake(opt.Value)

	if cmdData.Resolved == nil {
		return ""
	}

	// Fast path: direct key lookup.
	if uid, exists := cmdData.Resolved.Users[target]; exists {
		_ = uid // validate presence
		return target
	}

	// Fallback: iterate keys normalized the same way (handles float/string mismatches).
	for uid := range cmdData.Resolved.Users {
		if normalizeSnowflake(uid) == target {
			return uid
		}
	}

	return ""
}

// resolveRoleID looks up a role ID in the interaction's Resolved.Roles map,
// matching against the given option's raw value after normalization.
func resolveRoleID(opt *discordgo.ApplicationCommandInteractionDataOption, cmdData *discordgo.ApplicationCommandInteractionData) string {
	target := normalizeSnowflake(opt.Value)

	if cmdData.Resolved == nil {
		return ""
	}

	// Fast path: direct key lookup.
	if _, exists := cmdData.Resolved.Roles[target]; exists {
		return target
	}

	// Fallback: iterate keys normalized the same way.
	for rid := range cmdData.Resolved.Roles {
		if normalizeSnowflake(rid) == target {
			return rid
		}
	}

	return ""
}

// GetUserOption extracts a User ID from the named option in the interaction.
// The option must be of type ApplicationCommandOptionUser. This function
// handles all the edge cases around discordgo's large integer encoding and
// Resolved map lookups in one place, keeping command handlers clean.
func GetUserOption(i *discordgo.InteractionCreate, options []*discordgo.ApplicationCommandInteractionDataOption, name string) (string, error) {
	cmdData, ok := i.Data.(*discordgo.ApplicationCommandInteractionData)
	if !ok {
		return "", ErrOptionNotFound
	}

	for _, opt := range options {
		if opt.Name != name {
			continue
		}
		if opt.Type != discordgo.ApplicationCommandOptionUser {
			return "", ErrOptionUnexpectedType
		}
		userID := resolveUserID(opt, cmdData)
		if userID == "" {
			return "", ErrOptionNotFound
		}
		return userID, nil
	}
	return "", ErrOptionNotFound
}

// GetRoleOption extracts a Role ID from the named option in the interaction.
// The option must be of type ApplicationCommandOptionRole. Uses the same
// robust normalization strategy as GetUserOption.
func GetRoleOption(i *discordgo.InteractionCreate, options []*discordgo.ApplicationCommandInteractionDataOption, name string) (string, error) {
	cmdData, ok := i.Data.(*discordgo.ApplicationCommandInteractionData)
	if !ok {
		return "", ErrOptionNotFound
	}

	for _, opt := range options {
		if opt.Name != name {
			continue
		}
		if opt.Type != discordgo.ApplicationCommandOptionRole {
			return "", ErrOptionUnexpectedType
		}
		roleID := resolveRoleID(opt, cmdData)
		if roleID == "" {
			return "", ErrOptionNotFound
		}
		return roleID, nil
	}
	return "", ErrOptionNotFound
}
