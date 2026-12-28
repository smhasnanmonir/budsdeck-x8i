package content

import "budsdeck/internal/profile"

// Option is one labelled choice backed by a typed protocol value.
type Option[T comparable] struct {
	Value       T
	Label       string
	Description string
}

// NoiseCopy is the copy and icon key for one noise control mode.
type NoiseCopy struct {
	Mode        profile.NoiseMode
	Label       string
	Icon        string
	Description string
}

// NoiseModes is every noise mode in display order.
var NoiseModes = []NoiseCopy{
	{profile.NoiseCancelling, "Noise cancelling", "noise-anc", "Block background noise out."},
	{profile.NoiseOff, "Off", "noise-off", "Disable noise cancellation and awareness mode."},
	{profile.NoiseAwareness, "Awareness", "noise-awareness", "Ambient sound mode"},
}

// NoiseCopyFor returns the copy for a noise mode.
func NoiseCopyFor(mode profile.NoiseMode) NoiseCopy {
	for _, n := range NoiseModes {
		if n.Mode == mode {
			return n
		}
	}
	return NoiseModes[0]
}

// ANCLevelCopy is the copy for one ANC depth level.
type ANCLevelCopy struct {
	Level       profile.ANCLevel
	Label       string
	Description string
}

// ANCLevels is every ANC depth in display order.
var ANCLevels = []ANCLevelCopy{
	{profile.LevelIntelligent, "Intelligent", "Adapts to your surroundings automatically"},
	{profile.LevelCozy, "Cozy", "Light noise reduction for quiet spaces"},
	{profile.LevelModerate, "Moderate", "Balanced noise reduction for daily commutes"},
	{profile.LevelUltra, "Ultra", "Maximum noise reduction for loud places"},
}

// ANCLevelCopyFor returns the copy for an ANC depth level.
func ANCLevelCopyFor(level profile.ANCLevel) ANCLevelCopy {
	for _, l := range ANCLevels {
		if l.Level == level {
			return l
		}
	}
	return ANCLevels[0]
}

// Summary is the one-line confirmed noise description used in pills and
// toasts, for example "Noise cancelling · Ultra".
func NoiseSummary(noise profile.NoiseState) string {
	mode := NoiseCopyFor(noise.Mode).Label
	if noise.Mode != profile.NoiseCancelling {
		return mode
	}
	return mode + " · " + ANCLevelCopyFor(noise.Level).Label
}

// NoiseToast is the success toast after noise control is confirmed.
func NoiseToast(noise profile.NoiseState) string {
	return NoiseSummary(noise) + " — confirmed by earbuds"
}

// ANCLevelToast is the success toast after the ANC depth is confirmed.
func ANCLevelToast(level profile.ANCLevel) string {
	return "ANC depth set to " + ANCLevelCopyFor(level).Label + " — confirmed by earbuds"
}
