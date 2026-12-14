package discord

import (
	"os"
	"path/filepath"
	"strings"

	"installer/types"
)

func init() {
	home, err := os.UserHomeDir()

	// `{Name}` is the channel's display name ("Discord Canary"), which names the
	// app bundle. `{channel}` is its data folder ("discordcanary").
	//
	// A classic install keeps app.asar inside the application bundle, at
	// {Name}.app/Contents/Resources.
	// Example: `/Applications/Discord Canary.app/Contents/Resources/app.asar`.
	classic := []string{
		filepath.Join("/", "Applications", "{Name}.app"),
	}

	// The updater copies the real app under Application Support and runs it from
	// there, in the same versioned scheme as Windows and Linux. It leaves
	// /Applications/{Name}.app as a thin launcher holding only `launcher.conf` and
	// assets, with no app.asar of its own.
	// Example: `~/Library/Application Support/discordcanary`.
	// Resources: `~/Library/Application Support/discordcanary/app-0.0.1598/Discord Canary.app/Contents/Resources/app.asar`.
	updater := []string{}

	// Only search home-relative locations when the home dir resolved; otherwise
	// the joins would produce relative paths anchored at the current working
	// directory.
	if err == nil && home != "" {
		classic = append(classic, filepath.Join(home, "Applications", "{Name}.app"))
		updater = append(updater, filepath.Join(home, "Library", "Application Support", "{channel}"))
	}

	// The updater's layout is searched first. While Discord converts an install
	// the launcher still holds a full app.asar, so both layouts validate at once,
	// and the copy under Application Support is the one Discord actually runs.
	// sortInstalls keeps this order for installs of equal version.
	paths := append(updater, classic...)

	for _, channel := range types.Channels {
		for _, path := range paths {
			folder := strings.ReplaceAll(path, "{Name}", channel.Name())
			folder = strings.ReplaceAll(folder, "{channel}", channel.DataFolder())
			searchPaths = append(searchPaths, folder)
		}
	}

	allDiscordInstalls = GetAllInstalls()
}

func Validate(proposed string) *DiscordInstall {
	return validateUnixStyleInstall(proposed, false, false)
}

// DefaultBrowseDir is where the "browse for Discord" dialog should open. The
// updater installs the real app under Application Support and leaves only a
// launcher in /Applications. Of the two layouts, the updater's is the one a user
// has to browse for. The dialog opens in /Applications instead when the home dir
// doesn't resolve.
func DefaultBrowseDir() string {
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return filepath.Join(home, "Library", "Application Support")
	}

	return filepath.Join("/", "Applications")
}
