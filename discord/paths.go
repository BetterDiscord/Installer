package discord

import (
	"installer/types"
	"installer/utils"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

var searchPaths []string
var versionRegex = regexp.MustCompile(`[0-9]+\.[0-9]+\.[0-9]+`)
var allDiscordInstalls map[types.DiscordChannel][]*DiscordInstall

func GetAllInstalls() map[types.DiscordChannel][]*DiscordInstall {
	allDiscordInstalls = map[types.DiscordChannel][]*DiscordInstall{}

	for _, path := range searchPaths {
		if result := Validate(path); result != nil {
			allDiscordInstalls[result.Channel] = append(allDiscordInstalls[result.Channel], result)
		}
	}

	sortInstalls()

	return allDiscordInstalls
}

func GetVersion(proposed string) string {
	for folder := range strings.SplitSeq(proposed, string(filepath.Separator)) {
		if version := versionRegex.FindString(folder); version != "" {
			return version
		}
	}
	return ""
}

func GetChannel(proposed string) types.DiscordChannel {
	// Iterate from the leaf toward the root: the channel identifier always sits
	// closest to the leaf (e.g. `.../discordcanary/app-x/resources`), so scanning
	// backwards avoids false matches on a parent segment that happens to contain a
	// channel name (e.g. a home dir at `/home/discord`).
	//
	// On macOS the leaf-most identifier is the nested bundle's name. That works
	// only because the updater names the bundle for its own channel, as in
	// `discordcanary/app-x/Discord Canary.app`. A generic `Discord.app` under a
	// channel's folder would read as Stable, so build_info.json stays the primary
	// source and this is the fallback.
	//
	// Normalize to forward slashes before splitting so a Windows path that mixes
	// separators (backslashes and forward slashes, which the OS treats
	// interchangeably) still segments cleanly.
	segments := strings.Split(filepath.ToSlash(proposed), "/")
	for i := len(segments) - 1; i >= 0; i-- {
		// Normalize the segment so macOS bundle names ("Discord Canary.app") and
		// flatpak channel dirs ("discord-canary") both match the channel names
		// ("discordcanary").
		normalized := strings.ToLower(segments[i])
		normalized = strings.TrimSuffix(normalized, ".app")
		normalized = strings.ReplaceAll(normalized, " ", "")
		normalized = strings.ReplaceAll(normalized, "-", "")
		for _, channel := range types.Channels {
			if normalized == channel.DataFolder() {
				return channel
			}
		}
	}
	return types.Stable
}

func GetSuggestedPath(channel types.DiscordChannel) string {
	if len(allDiscordInstalls[channel]) > 0 {
		return allDiscordInstalls[channel][0].ResourcesPath
	}
	return ""
}

func AddCustomPath(proposed string) *DiscordInstall {
	result := Validate(proposed)
	if result == nil {
		return nil
	}

	// Check if this already exists in our list and return reference
	index := slices.IndexFunc(allDiscordInstalls[result.Channel], func(d *DiscordInstall) bool { return d.ResourcesPath == result.ResourcesPath })
	if index >= 0 {
		return allDiscordInstalls[result.Channel][index]
	}

	allDiscordInstalls[result.Channel] = append(allDiscordInstalls[result.Channel], result)

	sortInstalls()

	return result
}

func ResolvePath(proposed string) *DiscordInstall {
	for channel := range allDiscordInstalls {
		index := slices.IndexFunc(allDiscordInstalls[channel], func(d *DiscordInstall) bool { return d.ResourcesPath == proposed })
		if index >= 0 {
			return allDiscordInstalls[channel][index]
		}
	}

	// If it wasn't found as an existing install, try to add it
	return AddCustomPath(proposed)
}

func sortInstalls() {
	for channel := range allDiscordInstalls {
		// Stable, so two installs of the same version keep the order they were
		// discovered in, which is the order of searchPaths. That order is where
		// each platform expresses its own preference, such as macOS putting the
		// copy Discord runs ahead of the launcher bundle.
		slices.SortStableFunc(allDiscordInstalls[channel], func(a, b *DiscordInstall) int {
			// Descending (highest version first) with a numeric compare so
			// e.g. 1.0.10000 sorts above 1.0.9999.
			return utils.CompareVersions(b.Version, a.Version)
		})
	}
}
