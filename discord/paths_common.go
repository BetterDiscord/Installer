//go:build darwin || linux || windows

package discord

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"installer/types"
	"installer/utils"
)

// buildInfo mirrors the fields we care about in Discord's resources/build_info.json.
type buildInfo struct {
	ReleaseChannel string `json:"releaseChannel"`
	Version        string `json:"version"`
}

// readBuildInfo reads resources/build_info.json. The second return is false when
// the file is absent or unparseable, so callers can fall back to path parsing.
func readBuildInfo(resourcesDir string) (buildInfo, bool) {
	data, err := os.ReadFile(filepath.Join(resourcesDir, "build_info.json"))
	if err != nil {
		return buildInfo{}, false
	}

	var info buildInfo
	if err := json.Unmarshal(data, &info); err != nil {
		return buildInfo{}, false
	}

	return info, true
}

// hasDiscordApp reports whether dir is a Discord `resources` directory — that
// is, it contains Discord's app archive in *either* state:
//   - `app.asar` — a pristine (or freshly updated) install, and
//   - `betterdiscord.app.asar` — the original preserved after BetterDiscord
//     injects its shadow `app/` folder (at which point `app.asar` no longer
//     exists).
//
// Checking both is essential: once injected, an install would otherwise stop
// resolving, so users could no longer repair or — critically — uninstall it.
func hasDiscordApp(dir string) bool {
	return utils.Exists(filepath.Join(dir, "app.asar")) ||
		utils.Exists(filepath.Join(dir, "betterdiscord.app.asar"))
}

// resourcesInBundle returns the resources dir inside a macOS app bundle, or ""
// when that bundle holds no Discord app. It is the one place that knows where a
// bundle keeps its resources, since both a bundle the user browsed to and a
// bundle nested in a versioned dir resolve through it.
func resourcesInBundle(bundle string) string {
	if res := filepath.Join(bundle, "Contents", "Resources"); hasDiscordApp(res) {
		return res
	}

	return ""
}

// resourcesInAppDir returns the resources dir inside an `app-{version}` dir, or
// "" when there isn't one. Windows and Linux keep it at `app-{version}/resources`.
// On macOS the updater installs a whole app bundle instead, so the resources sit
// at `app-{version}/{Name}.app/Contents/Resources`.
//
// The bundle names come from the channels rather than from a directory listing,
// because Discord's data folder can deny enumeration while still allowing
// traversal to a known subpath. Every channel's bundle name is tried in every
// folder, because a channel's data folder does not always hold a bundle named
// after that channel, and hasDiscordApp is what decides.
func resourcesInAppDir(appDir string) string {
	if res := filepath.Join(appDir, "resources"); hasDiscordApp(res) {
		return res
	}

	for _, channel := range types.Channels {
		if res := resourcesInBundle(filepath.Join(appDir, channel.Name()+".app")); res != "" {
			return res
		}
	}

	return ""
}

// nextVersionRegex matches the single key in Discord's install-state/app.toml.
var nextVersionRegex = regexp.MustCompile(`(?m)^\s*next\s*=\s*"([^"]+)"`)

// wholeVersionRegex matches a version and nothing else. It is anchored where
// versionRegex is not, because versionRegex finds a version inside a longer
// folder name while this one decides whether a value read from a file is safe to
// join into a path. Anchoring is what rejects a value like `../0.0.427`.
var wholeVersionRegex = regexp.MustCompile(`^[0-9]+(\.[0-9]+)+$`)

// nextVersion returns the version Discord's updater will launch next, read from
// `install-state/app.toml` in the channel's data folder, or "" when that file is
// absent or holds nothing usable. Windows, Linux and macOS all write it.
//
// The file holds a single TOML key (`next = "0.0.427"`), so a matcher reads it
// rather than a TOML dependency. The value has to be a version and nothing else
// before any caller joins it into a path, so a malformed file cannot point
// resolution outside the data folder.
func nextVersion(base string) string {
	data, err := os.ReadFile(filepath.Join(base, "install-state", "app.toml"))
	if err != nil {
		return ""
	}

	match := nextVersionRegex.FindSubmatch(data)
	if match == nil {
		return ""
	}

	version := string(match[1])
	if !wholeVersionRegex.MatchString(version) {
		return ""
	}

	return version
}

// latestAppResources returns the resources dir of the highest-versioned
// `app-{version}` child of base, or "" when none qualify. Skipping
// broken/incomplete version dirs (e.g. from an interrupted Discord update) lets
// resolution fall back to a slightly older but valid install instead of failing.
// Sorting is numeric so 1.0.10000 beats 1.0.9999.
//
// It returns the resolved path rather than the dir name so the caller doesn't
// have to resolve the winner a second time.
func latestAppResources(base string) string {
	entries, err := os.ReadDir(base)
	if err != nil {
		return ""
	}

	bestResources := ""
	bestVersion := ""
	for _, entry := range entries {
		if !entry.IsDir() || !strings.HasPrefix(entry.Name(), "app-") {
			continue
		}
		version := strings.TrimPrefix(entry.Name(), "app-")
		if !versionRegex.MatchString(version) {
			continue
		}
		resources := resourcesInAppDir(filepath.Join(base, entry.Name()))
		if resources == "" {
			continue
		}
		if bestResources == "" || utils.CompareVersions(version, bestVersion) > 0 {
			bestResources, bestVersion = resources, version
		}
	}

	return bestResources
}

// isSnapPath reports whether a resolved resources path lives under a Snap mount
// (/snap/… or /var/lib/snapd/snap/…). Anchoring to the mount points avoids
// false-positives on unrelated paths that merely contain a "snap" segment — e.g.
// the home directory of a user named "snap" (/home/snap/…).
func isSnapPath(path string) bool {
	sep := string(filepath.Separator)
	return strings.HasPrefix(path, "snap"+sep) ||
		strings.HasPrefix(path, sep+"snap"+sep) ||
		strings.HasPrefix(path, sep+"var"+sep+"lib"+sep+"snapd"+sep+"snap"+sep)
}

// resolveResources locates the Discord `resources` directory, which holds
// Discord's app archive (see hasDiscordApp), from a variety of proposed inputs,
// returning "" when none is found:
//   - a resources dir itself (or macOS Contents/Resources), with the archive directly inside
//   - an `app-{version}` dir, which holds either a `resources` child or a macOS app bundle
//   - a dir that directly contains a `resources` child (flatpak files/{channel-})
//   - a base holding `app-{version}` dirs (Discord root / channel config dir), picking the one
//     Discord marked to launch next, or the newest valid one
func resolveResources(proposed string) string {
	if proposed == "" {
		return ""
	}

	// The proposed path is already the resources dir (or macOS Contents/Resources).
	if hasDiscordApp(proposed) {
		return proposed
	}

	if strings.HasPrefix(filepath.Base(proposed), "app-") {
		return resourcesInAppDir(proposed)
	}

	// A dir with a direct `resources` child (flatpak files/{channel-}).
	if res := filepath.Join(proposed, "resources"); hasDiscordApp(res) {
		return res
	}

	// A macOS app bundle the user browsed to.
	if res := resourcesInBundle(proposed); res != "" {
		return res
	}

	// A base containing versioned app dirs (Windows Discord root, Linux channel
	// dir, macOS Application Support channel dir). Discord records which version
	// it will launch next, so prefer that over inferring it from the dirs on
	// disk, which can hold a version the updater has not promoted. Fall back to
	// the newest valid dir when the marker is missing or names a dir with no app
	// archive, so an interrupted update still resolves.
	if version := nextVersion(proposed); version != "" {
		if res := resourcesInAppDir(filepath.Join(proposed, "app-"+version)); res != "" {
			return res
		}
	}
	if res := latestAppResources(proposed); res != "" {
		return res
	}

	return ""
}

// newResourcesInstall builds a DiscordInstall for a resolved resources dir,
// preferring build_info.json for channel/version and falling back to the path.
func newResourcesInstall(resourcesDir string) *DiscordInstall {
	channel := GetChannel(resourcesDir)
	version := GetVersion(resourcesDir)

	if info, ok := readBuildInfo(resourcesDir); ok {
		if info.ReleaseChannel != "" {
			channel = types.ParseChannel(info.ReleaseChannel)
		}
		if info.Version != "" {
			version = info.Version
		}
	}

	return &DiscordInstall{
		ResourcesPath: resourcesDir,
		Channel:       channel,
		Version:       version,
	}
}

// validateWindowsStyleInstall validates a Windows-style install (native Windows
// and WSL pointing at Windows Discord). The new updater lays out installs as
// Discord/app-{version}/resources/app.asar.
func validateWindowsStyleInstall(proposed string) *DiscordInstall {
	resources := resolveResources(proposed)
	if resources == "" {
		return nil
	}
	return newResourcesInstall(resources)
}

// validateUnixStyleInstall validates a Unix-style install (Linux native, macOS).
// Linux native mirrors the Windows layout under the config dir
// (~/.config/{channel}/app-{version}/resources), and macOS does the same under
// Application Support except that the versioned dir holds a whole app bundle
// (~/Library/Application Support/{channel}/app-{version}/{Name}.app/Contents/Resources).
// A classic macOS install instead keeps app.asar directly in the bundle's
// Contents/Resources. Flatpak/Snap are flagged via the resolved path.
func validateUnixStyleInstall(proposed string, detectFlatpak bool, detectSnap bool) *DiscordInstall {
	resources := resolveResources(proposed)
	if resources == "" {
		return nil
	}

	install := newResourcesInstall(resources)

	// Heuristic: infer packaging format from the resolved path. These substring
	// checks match the real Flatpak/Snap layouts in practice.
	if detectFlatpak {
		install.IsFlatpak = strings.Contains(resources, "com.discordapp.")
	}
	if detectSnap {
		install.IsSnap = isSnapPath(resources)
	}

	return install
}
