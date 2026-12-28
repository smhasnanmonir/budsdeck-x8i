package content

import "budsdeck/internal/profile"

// HoldModeCopy is the copy for one mode that can be in the press-and-hold
// noise control cycle.
type HoldModeCopy struct {
	Mode        profile.HoldModes
	Title       string
	Description string
}

// HoldModes lists the cycle modes in display order, matching the reference
// "Noise control modes" card.
var HoldModes = []HoldModeCopy{
	{profile.HoldANC, "Noise cancelling", "Block background noise out."},
	{profile.HoldOff, "Off", "Disable noise cancellation and awareness mode."},
	{profile.HoldAwareness, "Awareness", "Ambient sound mode"},
}

// HoldModeTitle returns the label for one mode bit.
func HoldModeTitle(mode profile.HoldModes) string {
	for _, m := range HoldModes {
		if m.Mode == mode {
			return m.Title
		}
	}
	return "Unknown"
}
