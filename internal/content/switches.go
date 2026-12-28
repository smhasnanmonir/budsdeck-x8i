package content

import (
	"strings"

	"budsdeck/internal/profile"
)

// SwitchCopy is the copy and icon key for one boolean sound setting.
type SwitchCopy struct {
	ID          profile.SwitchID
	Title       string
	Icon        string
	Description string
	// Effect is a short confirmation phrase, as in "Game mode turned on".
	Effect string
}

// SwitchOrder lists the four settings in display order, matching the
// reference Settings screen.
var SwitchOrder = []SwitchCopy{
	{
		ID:          profile.SwitchSpatial,
		Title:       SpatialShort,
		Icon:        "spatial",
		Description: "Turning it on can enhance spatial auditory experience; adaptive ANC and dynamic bass must be turned off first.",
		Effect:      "Spatial surround sound",
	},
	{
		ID:          profile.SwitchDynamicBass,
		Title:       DynamicBassShort,
		Icon:        "bass",
		Description: "Dynamically adjust the bass based on the volume level; adaptive ANC and spatial surround sound must be turned off first.",
		Effect:      "Dynamic bass",
	},
	{
		ID:          profile.SwitchGameMode,
		Title:       GameModeShort,
		Icon:        "game",
		Description: "Turning it on can shorten the transmission delay, and it will automatically turn off when Bluetooth is disconnected.",
		Effect:      "Game mode",
	},
	{
		ID:          profile.SwitchAdaptiveANC,
		Title:       AdaptiveANCShort,
		Icon:        "adaptive",
		Description: "Turning it on can optimize ANC performance; spatial surround sound and dynamic bass must be turned off first.",
		Effect:      "Adaptive ANC",
	},
}

// SwitchCopyFor returns the copy for one switch. Unknown ids return the game
// mode copy so callers never render an empty card.
func SwitchCopyFor(id profile.SwitchID) SwitchCopy {
	for _, s := range SwitchOrder {
		if s.ID == id {
			return s
		}
	}
	return SwitchOrder[0]
}

// SwitchTitles joins switch titles as an English list ("Spatial surround
// sound", "A and B", "A, B and C").
func SwitchTitles(ids []profile.SwitchID) string {
	names := make([]string, 0, len(ids))
	for _, id := range ids {
		names = append(names, SwitchCopyFor(id).Title)
	}
	switch len(names) {
	case 0:
		return ""
	case 1:
		return names[0]
	default:
		return strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1]
	}
}

// BlockedByHint explains which switches must be turned off first.
func BlockedByHint(blockers []profile.SwitchID) string {
	if len(blockers) == 0 {
		return ""
	}
	return "Turn off " + SwitchTitles(blockers) + " first."
}

// SwitchToast is the success toast after a switch is confirmed.
func SwitchToast(id profile.SwitchID, on bool) string {
	verb := "turned off"
	if on {
		verb = "turned on"
	}
	return SwitchCopyFor(id).Effect + " " + verb + " — confirmed by earbuds"
}

// SpatialBlockedMessage is the Home card explanation when Spatial audio is
// blocked by Adaptive ANC or Dynamic bass.
func SpatialBlockedMessage(blockers []profile.SwitchID) string {
	if len(blockers) == 0 {
		return ""
	}
	return "Turn off " + SwitchTitles(blockers) + " in Settings to use spatial audio."
}

// SpatialBlockerNames returns the switch titles currently blocking Spatial.
func SpatialBlockerNames(sw profile.SwitchStates) []profile.SwitchID {
	return sw.ActiveConflicts(profile.SwitchSpatial)
}
