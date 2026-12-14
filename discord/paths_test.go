package discord

import (
	"installer/types"
	"path/filepath"
	"testing"
)

func TestGetVersion(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		expected string
	}{
		{
			name:     "Finds version in Windows style path",
			path:     filepath.Join("C:", "Users", "Me", "AppData", "Local", "Discord", "app-1.0.9002", "modules", "discord_desktop_core-1", "discord_desktop_core"),
			expected: "1.0.9002",
		},
		{
			name:     "Finds version in Unix style path",
			path:     filepath.Join("/home/me/.config/discord", "0.0.35", "modules", "discord_desktop_core"),
			expected: "0.0.35",
		},
		{
			name:     "No version",
			path:     filepath.Join("/home/me/.config/discord", "modules", "discord_desktop_core"),
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GetVersion(tt.path)
			if result != tt.expected {
				t.Errorf("GetVersion(%q) = %q, expected %q", tt.path, result, tt.expected)
			}
		})
	}
}

func TestGetChannel(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		expected types.DiscordChannel
	}{
		{
			name:     "Stable path",
			path:     filepath.Join("/home/me/.config/discord", "0.0.35", "modules", "discord_desktop_core"),
			expected: types.Stable,
		},
		{
			name:     "Canary path",
			path:     filepath.Join("/home/me/.config/discordcanary", "0.0.90", "modules", "discord_desktop_core"),
			expected: types.Canary,
		},
		{
			name:     "PTB path",
			path:     filepath.Join("/home/me/.config/discordptb", "0.0.56", "modules", "discord_desktop_core"),
			expected: types.PTB,
		},
		{
			name:     "Unknown defaults to stable",
			path:     filepath.Join("/home/me/.config/discordunknown", "0.0.56", "modules", "discord_desktop_core"),
			expected: types.Stable,
		},
		{
			name:     "Windows path names",
			path:     filepath.Join("C:", "Users", "Me", "AppData", "Local", "DiscordCanary", "app-1.0.9002", "modules", "discord_desktop_core-1", "discord_desktop_core"),
			expected: types.Canary,
		},
		{
			name:     "macOS bundle name",
			path:     filepath.Join("/Applications", "Discord Canary.app", "Contents", "Resources"),
			expected: types.Canary,
		},
		{
			name:     "macOS stable bundle name",
			path:     filepath.Join("/Applications", "Discord.app", "Contents", "Resources"),
			expected: types.Stable,
		},
		{
			name:     "flatpak dashed canary dir",
			path:     filepath.Join("/var", "lib", "flatpak", "app", "com.discordapp.DiscordCanary", "current", "active", "files", "discord-canary", "resources"),
			expected: types.Canary,
		},
		{
			name:     "flatpak dashed ptb dir",
			path:     filepath.Join("/var", "lib", "flatpak", "app", "com.discordapp.DiscordPTB", "current", "active", "files", "discord-ptb", "resources"),
			expected: types.PTB,
		},
		{
			name:     "flatpak stable dir",
			path:     filepath.Join("/var", "lib", "flatpak", "app", "com.discordapp.Discord", "current", "active", "files", "discord", "resources"),
			expected: types.Stable,
		},
		{
			// The updater's macOS layout, where the channel comes from the nested
			// bundle's own name rather than from the data folder above it.
			name:     "nested macOS canary bundle",
			path:     filepath.Join("/Users/me/Library/Application Support/discordcanary", "app-0.0.1598", "Discord Canary.app", "Contents", "Resources"),
			expected: types.Canary,
		},
		{
			name:     "nested macOS ptb bundle",
			path:     filepath.Join("/Users/me/Library/Application Support/discordptb", "app-0.0.1598", "Discord PTB.app", "Contents", "Resources"),
			expected: types.PTB,
		},
		{
			name:     "nested macOS stable bundle",
			path:     filepath.Join("/Users/me/Library/Application Support/discord", "app-0.0.424", "Discord.app", "Contents", "Resources"),
			expected: types.Stable,
		},
		{
			name:     "home dir named discord does not mask a canary install",
			path:     filepath.Join("/home/discord/.config/discordcanary", "app-0.0.90", "resources"),
			expected: types.Canary,
		},
		{
			name:     "home dir named discord does not mask a canary bundle",
			path:     filepath.Join("/home/discord/Applications", "Discord Canary.app", "Contents", "Resources"),
			expected: types.Canary,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GetChannel(tt.path)
			if result != tt.expected {
				t.Errorf("GetChannel(%q) = %v, expected %v", tt.path, result, tt.expected)
			}
		})
	}
}

// Two installs of the same version keep discovery order, which is how each
// platform expresses a preference between layouts. On macOS the copy Discord
// runs is searched before the launcher bundle, and a tie must not reshuffle it.
func TestSortInstallsKeepsDiscoveryOrderOnTie(t *testing.T) {
	saved := allDiscordInstalls
	t.Cleanup(func() { allDiscordInstalls = saved })

	hostCopy := "/Users/me/Library/Application Support/discord/app-0.0.424/Discord.app/Contents/Resources"
	launcher := "/Applications/Discord.app/Contents/Resources"

	allDiscordInstalls = map[types.DiscordChannel][]*DiscordInstall{
		types.Stable: {
			{ResourcesPath: hostCopy, Channel: types.Stable, Version: "0.0.424"},
			{ResourcesPath: launcher, Channel: types.Stable, Version: "0.0.424"},
		},
	}

	sortInstalls()

	if got := GetSuggestedPath(types.Stable); got != hostCopy {
		t.Errorf("GetSuggestedPath(Stable) = %q, expected the host copy %q", got, hostCopy)
	}
}

// A higher version still wins regardless of discovery order.
func TestSortInstallsPrefersHigherVersion(t *testing.T) {
	saved := allDiscordInstalls
	t.Cleanup(func() { allDiscordInstalls = saved })

	older := "/Users/me/Library/Application Support/discord/app-0.0.424/Discord.app/Contents/Resources"
	newer := "/Users/me/Library/Application Support/discord/app-0.0.9999/Discord.app/Contents/Resources"

	allDiscordInstalls = map[types.DiscordChannel][]*DiscordInstall{
		types.Stable: {
			{ResourcesPath: older, Channel: types.Stable, Version: "0.0.424"},
			{ResourcesPath: newer, Channel: types.Stable, Version: "0.0.9999"},
		},
	}

	sortInstalls()

	if got := GetSuggestedPath(types.Stable); got != newer {
		t.Errorf("GetSuggestedPath(Stable) = %q, expected the newer %q", got, newer)
	}
}
