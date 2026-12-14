package types

import (
	"runtime"
	"strings"
)

// DiscordChannel represents a Discord release channel (Stable, PTB, Canary)
type DiscordChannel int

const (
	Stable DiscordChannel = iota
	Canary
	PTB
)

// All available Discord channels
var Channels = []DiscordChannel{Stable, Canary, PTB}

// Used for logging, etc
func (channel DiscordChannel) String() string {
	switch channel {
	case Stable:
		return "stable"
	case Canary:
		return "canary"
	case PTB:
		return "ptb"
	}
	return ""
}

// Display returns the display name of the Discord channel
func (channel DiscordChannel) Display() string {
	switch channel {
	case Stable:
		return "Stable"
	case Canary:
		return "Canary"
	case PTB:
		return "PTB"
	}
	return ""
}

// Used for user display
func (channel DiscordChannel) Name() string {
	switch channel {
	case Stable:
		return "Discord"
	case Canary:
		return "Discord Canary"
	case PTB:
		return "Discord PTB"
	}
	return ""
}

// DataFolder returns the name of Discord's own data folder for the channel,
// which is `discord`, `discordcanary`, or `discordptb`. That folder holds the
// versioned app dirs. The name is always lowercase, on every OS. A caller that
// matches it against a path segment lowercases the segment first, so Windows
// paths read from inside WSL match too.
func (channel DiscordChannel) DataFolder() string {
	return strings.ToLower(strings.ReplaceAll(channel.Name(), " ", ""))
}

// AppFolder returns the channel's name with the spaces removed and the
// capitalization kept: `Discord`, `DiscordCanary`, `DiscordPTB`. Windows names
// the app install folder this way (`%LOCALAPPDATA%\DiscordCanary`), and
// Flatpak's application ID ends with the same string.
func (channel DiscordChannel) AppFolder() string {
	return strings.ReplaceAll(channel.Name(), " ", "")
}

// Exe returns the executable name for the release channel
func (channel DiscordChannel) Exe() string {
	name := channel.Name()

	if runtime.GOOS != "darwin" {
		name = strings.ReplaceAll(name, " ", "")
	}

	if runtime.GOOS == "windows" {
		name = name + ".exe"
	}

	return name
}

// ParseChannel converts a string input to a DiscordChannel type
func ParseChannel(input string) DiscordChannel {
	switch strings.ToLower(input) {
	case "stable":
		return Stable
	case "canary":
		return Canary
	case "ptb":
		return PTB
	}
	return Stable
}

// Used by Wails for type serialization
func (channel DiscordChannel) TSName() string {
	return strings.ToUpper(channel.String())
}
