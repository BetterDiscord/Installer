package discord

import (
	"os"
	"path/filepath"
	"testing"

	"installer/types"
)

// writeAppAsar creates a resources dir seeded with an app.asar.
func writeAppAsar(t *testing.T, resourcesDir string) {
	t.Helper()
	if err := os.MkdirAll(resourcesDir, 0755); err != nil {
		t.Fatalf("Failed to create resources dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(resourcesDir, "app.asar"), []byte("test"), 0644); err != nil {
		t.Fatalf("Failed to write app.asar: %v", err)
	}
}

// writeInjectedResources creates a resources dir in the *injected* state:
// app.asar has been renamed to betterdiscord.app.asar and a shadow app/ exists.
func writeInjectedResources(t *testing.T, resourcesDir string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(resourcesDir, "app"), 0755); err != nil {
		t.Fatalf("Failed to create app dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(resourcesDir, "betterdiscord.app.asar"), []byte("preserved"), 0644); err != nil {
		t.Fatalf("Failed to write preserved asar: %v", err)
	}
	if err := os.WriteFile(filepath.Join(resourcesDir, "app", "index.js"), []byte("// bd"), 0644); err != nil {
		t.Fatalf("Failed to write index.js: %v", err)
	}
}

// Regression: an install stays resolvable after injection (app.asar renamed to
// betterdiscord.app.asar). If it didn't, users couldn't repair or uninstall it.
func TestValidateWindowsStyleInstall_ResolvesInjected(t *testing.T) {
	tmpDir := t.TempDir()
	root := filepath.Join(tmpDir, "Discord")
	resources := filepath.Join(root, "app-1.0.9002", "resources")
	writeInjectedResources(t, resources) // no app.asar, only betterdiscord.app.asar

	result := validateWindowsStyleInstall(root)
	if result == nil {
		t.Fatalf("injected install must still resolve for %s", root)
	}
	if result.ResourcesPath != resources {
		t.Errorf("ResourcesPath = %s, expected %s", result.ResourcesPath, resources)
	}
}

func TestResolveResources_InjectedResourcesDir(t *testing.T) {
	// Browsing/uninstalling straight to an injected resources dir must resolve.
	resources := filepath.Join(t.TempDir(), "resources")
	writeInjectedResources(t, resources)

	if got := resolveResources(resources); got != resources {
		t.Errorf("resolveResources(injected) = %q, expected %q", got, resources)
	}
}

func TestValidateWindowsStyleInstall_FromDiscordRoot(t *testing.T) {
	tmpDir := t.TempDir()
	root := filepath.Join(tmpDir, "Discord")
	resources := filepath.Join(root, "app-1.0.9002", "resources")
	writeAppAsar(t, resources)

	result := validateWindowsStyleInstall(root)
	if result == nil {
		t.Fatalf("Expected install for %s", root)
	}
	if result.ResourcesPath != resources {
		t.Errorf("ResourcesPath = %s, expected %s", result.ResourcesPath, resources)
	}
}

func TestValidateWindowsStyleInstall_PicksLatestVersion(t *testing.T) {
	tmpDir := t.TempDir()
	root := filepath.Join(tmpDir, "Discord")
	// An older leftover version dir plus the current one.
	writeAppAsar(t, filepath.Join(root, "app-1.0.9002", "resources"))
	latest := filepath.Join(root, "app-1.0.10000", "resources")
	writeAppAsar(t, latest)

	result := validateWindowsStyleInstall(root)
	if result == nil {
		t.Fatalf("Expected install for %s", root)
	}
	if result.ResourcesPath != latest {
		t.Errorf("ResourcesPath = %s, expected latest %s", result.ResourcesPath, latest)
	}
}

func TestValidateWindowsStyleInstall_FromAppFolder(t *testing.T) {
	tmpDir := t.TempDir()
	versionDir := filepath.Join(tmpDir, "Discord", "app-1.0.9002")
	resources := filepath.Join(versionDir, "resources")
	writeAppAsar(t, resources)

	result := validateWindowsStyleInstall(versionDir)
	if result == nil {
		t.Fatalf("Expected install for %s", versionDir)
	}
	if result.ResourcesPath != resources {
		t.Errorf("ResourcesPath = %s, expected %s", result.ResourcesPath, resources)
	}
}

func TestValidateWindowsStyleInstall_FromResourcesFolder(t *testing.T) {
	resources := filepath.Join(t.TempDir(), "resources")
	writeAppAsar(t, resources)

	result := validateWindowsStyleInstall(resources)
	if result == nil {
		t.Fatalf("Expected install for %s", resources)
	}
	if result.ResourcesPath != resources {
		t.Errorf("ResourcesPath = %s, expected %s", result.ResourcesPath, resources)
	}
}

func TestValidateWindowsStyleInstall_MissingAsar(t *testing.T) {
	tmpDir := t.TempDir()
	root := filepath.Join(tmpDir, "Discord")
	// resources dir exists but has no app.asar.
	if err := os.MkdirAll(filepath.Join(root, "app-1.0.9002", "resources"), 0755); err != nil {
		t.Fatalf("Failed to create resources dir: %v", err)
	}

	if result := validateWindowsStyleInstall(root); result != nil {
		t.Fatalf("Expected no install when app.asar is missing")
	}
}

func TestValidateUnixStyleInstall_FromChannelRoot(t *testing.T) {
	tmpDir := t.TempDir()
	root := filepath.Join(tmpDir, "discord")
	resources := filepath.Join(root, "app-0.0.90", "resources")
	writeAppAsar(t, resources)

	result := validateUnixStyleInstall(root, true, true)
	if result == nil {
		t.Fatalf("Expected install for %s", root)
	}
	if result.ResourcesPath != resources {
		t.Errorf("ResourcesPath = %s, expected %s", result.ResourcesPath, resources)
	}
	if result.IsFlatpak || result.IsSnap {
		t.Errorf("plain path should not flag flatpak/snap: %+v", result)
	}
}

func TestValidateUnixStyleInstall_FromVersionFolder(t *testing.T) {
	tmpDir := t.TempDir()
	versionDir := filepath.Join(tmpDir, "discord", "app-0.0.90")
	resources := filepath.Join(versionDir, "resources")
	writeAppAsar(t, resources)

	result := validateUnixStyleInstall(versionDir, true, true)
	if result == nil {
		t.Fatalf("Expected install for %s", versionDir)
	}
	if result.ResourcesPath != resources {
		t.Errorf("ResourcesPath = %s, expected %s", result.ResourcesPath, resources)
	}
}

func TestValidateUnixStyleInstall_FlatpakDetection(t *testing.T) {
	tmpDir := t.TempDir()
	// Flatpak deployment layout: files/{channel-}/resources (no app-* segment).
	resources := filepath.Join(tmpDir, "com.discordapp.Discord", "files", "discord", "resources")
	writeAppAsar(t, resources)

	result := validateUnixStyleInstall(resources, true, false)
	if result == nil {
		t.Fatalf("Expected install for %s", resources)
	}
	if !result.IsFlatpak {
		t.Fatalf("Expected flatpak detection for %s", resources)
	}
	if result.IsSnap {
		t.Fatalf("Did not expect snap detection")
	}
}

func TestValidateUnixStyleInstall_MacOSBundle(t *testing.T) {
	// macOS: app.asar lives in {Bundle}.app/Contents/Resources; channel/version
	// come from build_info.json (the bundle name has a space and no version).
	tmpDir := t.TempDir()
	bundle := filepath.Join(tmpDir, "Discord Canary.app")
	resources := filepath.Join(bundle, "Contents", "Resources")
	writeAppAsar(t, resources)
	if err := os.WriteFile(filepath.Join(resources, "build_info.json"),
		[]byte(`{"releaseChannel":"canary","version":"1.0.1"}`), 0644); err != nil {
		t.Fatalf("write build_info: %v", err)
	}

	// Resolving from the bundle path (as a user browsing to Discord.app would).
	result := validateUnixStyleInstall(bundle, false, false)
	if result == nil {
		t.Fatalf("Expected install for bundle %s", bundle)
	}
	if result.ResourcesPath != resources {
		t.Errorf("ResourcesPath = %s, expected %s", result.ResourcesPath, resources)
	}
	if result.Channel != types.Canary {
		t.Errorf("Channel = %v, expected Canary", result.Channel)
	}
	if result.Version != "1.0.1" {
		t.Errorf("Version = %q, expected 1.0.1", result.Version)
	}
}

func TestIsSnapPath(t *testing.T) {
	sep := string(filepath.Separator)
	tests := []struct {
		name string
		path string
		want bool
	}{
		{"snap mount", sep + filepath.Join("snap", "discord", "current", "resources"), true},
		{"snapd mount", sep + filepath.Join("var", "lib", "snapd", "snap", "discord", "resources"), true},
		{"user named snap", sep + filepath.Join("home", "snap", ".config", "discord", "resources"), false},
		{"mysnap segment", sep + filepath.Join("home", "u", "mysnap", "discord", "resources"), false},
		{"native config", sep + filepath.Join("home", "u", ".config", "discord", "app-1.0.1", "resources"), false},
	}
	for _, tt := range tests {
		if got := isSnapPath(tt.path); got != tt.want {
			t.Errorf("%s: isSnapPath(%q) = %v, want %v", tt.name, tt.path, got, tt.want)
		}
	}
}

// An interrupted Discord update can leave a higher-versioned app-* dir with a
// broken/empty resources folder next to a valid older one. Resolution must fall
// back to the valid older version rather than failing outright.
func TestValidateWindowsStyleInstall_SkipsBrokenLatestVersion(t *testing.T) {
	tmpDir := t.TempDir()
	root := filepath.Join(tmpDir, "Discord")

	valid := filepath.Join(root, "app-1.0.9002", "resources")
	writeAppAsar(t, valid)

	// Newer version dir exists but its resources has no app.asar (broken update).
	if err := os.MkdirAll(filepath.Join(root, "app-1.0.10000", "resources"), 0755); err != nil {
		t.Fatalf("create broken version dir: %v", err)
	}

	result := validateWindowsStyleInstall(root)
	if result == nil {
		t.Fatal("expected resolution to fall back to the valid older version")
	}
	if result.ResourcesPath != valid {
		t.Errorf("ResourcesPath = %s, expected valid older %s", result.ResourcesPath, valid)
	}
}

func TestReadBuildInfo(t *testing.T) {
	t.Run("present", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "build_info.json"),
			[]byte(`{"releaseChannel":"canary","version":"1.0.1234"}`), 0644); err != nil {
			t.Fatalf("write build_info: %v", err)
		}
		info, ok := readBuildInfo(dir)
		if !ok {
			t.Fatal("expected ok=true for a present build_info.json")
		}
		if info.ReleaseChannel != "canary" || info.Version != "1.0.1234" {
			t.Errorf("parsed = %+v", info)
		}
	})

	t.Run("absent", func(t *testing.T) {
		if _, ok := readBuildInfo(t.TempDir()); ok {
			t.Error("expected ok=false when build_info.json is absent")
		}
	})

	t.Run("malformed", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "build_info.json"), []byte("{not json"), 0644); err != nil {
			t.Fatalf("write: %v", err)
		}
		if _, ok := readBuildInfo(dir); ok {
			t.Error("expected ok=false for malformed build_info.json")
		}
	})
}

func TestNewResourcesInstall_PrefersBuildInfo(t *testing.T) {
	// Path segments say stable/no-version, but build_info.json says canary/1.0.5.
	resources := filepath.Join(t.TempDir(), "discord", "app-0.0.1", "resources")
	writeAppAsar(t, resources)
	if err := os.WriteFile(filepath.Join(resources, "build_info.json"),
		[]byte(`{"releaseChannel":"canary","version":"1.0.5"}`), 0644); err != nil {
		t.Fatalf("write build_info: %v", err)
	}

	install := newResourcesInstall(resources)
	if install.Channel != types.Canary {
		t.Errorf("Channel = %v, expected Canary from build_info", install.Channel)
	}
	if install.Version != "1.0.5" {
		t.Errorf("Version = %q, expected 1.0.5 from build_info", install.Version)
	}
}

func TestNewResourcesInstall_FallsBackToPath(t *testing.T) {
	// No build_info.json → channel/version come from the path.
	resources := filepath.Join(t.TempDir(), "discordcanary", "app-0.0.90", "resources")
	writeAppAsar(t, resources)

	install := newResourcesInstall(resources)
	if install.Channel != types.Canary {
		t.Errorf("Channel = %v, expected Canary from path", install.Channel)
	}
	if install.Version != "0.0.90" {
		t.Errorf("Version = %q, expected 0.0.90 from path", install.Version)
	}
}

// The macOS updater installs the real app under Application Support, nesting a
// whole bundle inside the versioned dir instead of a bare resources dir
// (BetterDiscord issue #2327).
func TestValidateUnixStyleInstall_FromApplicationSupportChannelDir(t *testing.T) {
	channelDir := filepath.Join(t.TempDir(), "discord")
	resources := filepath.Join(channelDir, "app-0.0.424", "Discord.app", "Contents", "Resources")
	writeAppAsar(t, resources)

	result := validateUnixStyleInstall(channelDir, false, false)
	if result == nil {
		t.Fatalf("Expected install for %s", channelDir)
	}
	if result.ResourcesPath != resources {
		t.Errorf("ResourcesPath = %s, expected %s", result.ResourcesPath, resources)
	}
	if result.Version != "0.0.424" {
		t.Errorf("Version = %q, expected 0.0.424 from path", result.Version)
	}
}

func TestResolveResources_NestedBundleFromVersionDir(t *testing.T) {
	versionDir := filepath.Join(t.TempDir(), "discord", "app-0.0.424")
	resources := filepath.Join(versionDir, "Discord.app", "Contents", "Resources")
	writeAppAsar(t, resources)

	if got := resolveResources(versionDir); got != resources {
		t.Errorf("resolveResources(%q) = %q, expected %q", versionDir, got, resources)
	}
}

// A channel's data folder does not necessarily hold a bundle named after that
// channel, so every channel's bundle name is tried in every folder.
func TestResolveResources_NestedBundleNameNotChannelName(t *testing.T) {
	channelDir := filepath.Join(t.TempDir(), "discordcanary")
	resources := filepath.Join(channelDir, "app-0.0.700", "Discord.app", "Contents", "Resources")
	writeAppAsar(t, resources)

	if got := resolveResources(channelDir); got != resources {
		t.Errorf("resolveResources(%q) = %q, expected %q", channelDir, got, resources)
	}
}

func TestResolveResources_NestedBundlePicksLatestVersion(t *testing.T) {
	channelDir := filepath.Join(t.TempDir(), "discord")
	older := filepath.Join(channelDir, "app-0.0.424", "Discord.app", "Contents", "Resources")
	newer := filepath.Join(channelDir, "app-0.0.9999", "Discord.app", "Contents", "Resources")
	writeAppAsar(t, older)
	writeAppAsar(t, newer)

	if got := resolveResources(channelDir); got != newer {
		t.Errorf("resolveResources(%q) = %q, expected %q", channelDir, got, newer)
	}
}

// Regression, matching the bare-resources case above: a nested bundle has to
// stay resolvable after injection or the user can't repair or uninstall it.
func TestResolveResources_NestedBundleResolvesInjected(t *testing.T) {
	channelDir := filepath.Join(t.TempDir(), "discord")
	resources := filepath.Join(channelDir, "app-0.0.424", "Discord.app", "Contents", "Resources")
	writeInjectedResources(t, resources)

	if got := resolveResources(channelDir); got != resources {
		t.Errorf("resolveResources(%q) = %q, expected %q", channelDir, got, resources)
	}
}

// An incomplete version dir (e.g. an interrupted update) is skipped so
// resolution falls back to the older but valid install.
func TestResolveResources_NestedBundleSkipsBrokenLatestVersion(t *testing.T) {
	channelDir := filepath.Join(t.TempDir(), "discord")
	valid := filepath.Join(channelDir, "app-0.0.424", "Discord.app", "Contents", "Resources")
	writeAppAsar(t, valid)
	broken := filepath.Join(channelDir, "app-0.0.9999", "Discord.app", "Contents", "Resources")
	if err := os.MkdirAll(broken, 0755); err != nil {
		t.Fatalf("Failed to create broken version dir: %v", err)
	}

	if got := resolveResources(channelDir); got != valid {
		t.Errorf("resolveResources(%q) = %q, expected %q", channelDir, got, valid)
	}
}

// writeInstallState writes Discord's install-state/app.toml into a channel's
// data folder, naming the version its updater will launch next.
func writeInstallState(t *testing.T, channelDir string, next string) {
	t.Helper()
	stateDir := filepath.Join(channelDir, "install-state")
	if err := os.MkdirAll(stateDir, 0755); err != nil {
		t.Fatalf("Failed to create install-state dir: %v", err)
	}
	contents := []byte("next = \"" + next + "\"\n")
	if err := os.WriteFile(filepath.Join(stateDir, "app.toml"), contents, 0644); err != nil {
		t.Fatalf("Failed to write app.toml: %v", err)
	}
}

// Discord can leave a newer version on disk that it has not promoted, so the
// marker wins over the highest version number.
func TestResolveResources_PrefersVersionMarkedNext(t *testing.T) {
	channelDir := filepath.Join(t.TempDir(), "discord")
	marked := filepath.Join(channelDir, "app-0.0.427", "resources")
	newer := filepath.Join(channelDir, "app-0.0.999", "resources")
	writeAppAsar(t, marked)
	writeAppAsar(t, newer)
	writeInstallState(t, channelDir, "0.0.427")

	if got := resolveResources(channelDir); got != marked {
		t.Errorf("resolveResources(%q) = %q, expected the marked %q", channelDir, got, marked)
	}
}

// The same preference through the nested macOS bundle layout.
func TestResolveResources_PrefersVersionMarkedNextInBundle(t *testing.T) {
	channelDir := filepath.Join(t.TempDir(), "discordcanary")
	marked := filepath.Join(channelDir, "app-0.0.1660", "Discord Canary.app", "Contents", "Resources")
	newer := filepath.Join(channelDir, "app-0.0.9999", "Discord Canary.app", "Contents", "Resources")
	writeAppAsar(t, marked)
	writeAppAsar(t, newer)
	writeInstallState(t, channelDir, "0.0.1660")

	if got := resolveResources(channelDir); got != marked {
		t.Errorf("resolveResources(%q) = %q, expected the marked %q", channelDir, got, marked)
	}
}

// No marker, so resolution falls back to the newest valid dir.
func TestResolveResources_FallsBackWithoutInstallState(t *testing.T) {
	channelDir := filepath.Join(t.TempDir(), "discord")
	older := filepath.Join(channelDir, "app-0.0.425", "resources")
	newest := filepath.Join(channelDir, "app-0.0.427", "resources")
	writeAppAsar(t, older)
	writeAppAsar(t, newest)

	if got := resolveResources(channelDir); got != newest {
		t.Errorf("resolveResources(%q) = %q, expected the newest %q", channelDir, got, newest)
	}
}

// The marker names a dir that holds no app archive, e.g. an update interrupted
// after the marker was written. Resolution must not fail outright.
func TestResolveResources_FallsBackWhenMarkedVersionIsIncomplete(t *testing.T) {
	channelDir := filepath.Join(t.TempDir(), "discord")
	valid := filepath.Join(channelDir, "app-0.0.425", "resources")
	writeAppAsar(t, valid)
	if err := os.MkdirAll(filepath.Join(channelDir, "app-0.0.427", "resources"), 0755); err != nil {
		t.Fatalf("Failed to create incomplete version dir: %v", err)
	}
	writeInstallState(t, channelDir, "0.0.427")

	if got := resolveResources(channelDir); got != valid {
		t.Errorf("resolveResources(%q) = %q, expected the valid %q", channelDir, got, valid)
	}
}

func TestNextVersion(t *testing.T) {
	tests := []struct {
		name     string
		contents string
		expected string
	}{
		{"single key", "next = \"0.0.427\"\n", "0.0.427"},
		{"no trailing newline", "next = \"1.0.9271\"", "1.0.9271"},
		{"extra keys and spacing", "channel = \"stable\"\n  next   =   \"0.0.427\"\n", "0.0.427"},
		{"absent key", "channel = \"stable\"\n", ""},
		{"empty file", "", ""},
		{"not a version", "next = \"latest\"\n", ""},
		// The value reaches a filepath.Join, so anything that could climb out of
		// the data folder has to be rejected rather than joined.
		{"path traversal", "next = \"../../../../etc\"\n", ""},
		{"version with traversal", "next = \"../0.0.427\"\n", ""},
		{"version with trailing traversal", "next = \"0.0.427/../../etc\"\n", ""},
		{"four components", "next = \"1.0.9271.2\"\n", "1.0.9271.2"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			channelDir := t.TempDir()
			stateDir := filepath.Join(channelDir, "install-state")
			if err := os.MkdirAll(stateDir, 0755); err != nil {
				t.Fatalf("Failed to create install-state dir: %v", err)
			}
			if err := os.WriteFile(filepath.Join(stateDir, "app.toml"), []byte(tt.contents), 0644); err != nil {
				t.Fatalf("Failed to write app.toml: %v", err)
			}

			if got := nextVersion(channelDir); got != tt.expected {
				t.Errorf("nextVersion() = %q, expected %q", got, tt.expected)
			}
		})
	}
}

func TestNextVersion_NoFile(t *testing.T) {
	if got := nextVersion(t.TempDir()); got != "" {
		t.Errorf("nextVersion() = %q, expected \"\" when app.toml is absent", got)
	}
}
