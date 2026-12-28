package profile

import "fmt"

// NoiseMode is the active noise control mode.
type NoiseMode uint8

const (
	NoiseOff        NoiseMode = 0
	NoiseCancelling NoiseMode = 1
	NoiseAwareness  NoiseMode = 2
)

// NoiseModes lists every supported mode in display order.
var NoiseModes = []NoiseMode{NoiseCancelling, NoiseOff, NoiseAwareness}

// Valid reports whether m is a mode the X8i accepts.
func (m NoiseMode) Valid() bool { return m <= NoiseAwareness }

// String returns a stable machine label for logs and tests.
func (m NoiseMode) String() string {
	switch m {
	case NoiseOff:
		return "off"
	case NoiseCancelling:
		return "noise-cancelling"
	case NoiseAwareness:
		return "awareness"
	default:
		return fmt.Sprintf("noise-mode(%d)", uint8(m))
	}
}

// ANCLevel is the strength of noise cancelling (the "Mode" row).
type ANCLevel uint8

const (
	LevelIntelligent ANCLevel = 0
	LevelCozy        ANCLevel = 1
	LevelModerate    ANCLevel = 2
	LevelUltra       ANCLevel = 3
)

// ANCLevels lists every strength in display order.
var ANCLevels = []ANCLevel{LevelIntelligent, LevelCozy, LevelModerate, LevelUltra}

// Valid reports whether l is a level the X8i accepts.
func (l ANCLevel) Valid() bool { return l <= LevelUltra }

// String returns a stable machine label for logs and tests.
func (l ANCLevel) String() string {
	switch l {
	case LevelIntelligent:
		return "intelligent"
	case LevelCozy:
		return "cozy"
	case LevelModerate:
		return "moderate"
	case LevelUltra:
		return "ultra"
	default:
		return fmt.Sprintf("anc-level(%d)", uint8(l))
	}
}

// NoiseState is the confirmed noise control state. Level is kept even while
// the mode is Off or Awareness, because the earbuds remember it and the UI
// shows it disabled in those modes.
type NoiseState struct {
	Mode  NoiseMode
	Level ANCLevel
}

// ValidateNoise checks a desired noise control state.
func ValidateNoise(mode NoiseMode, level ANCLevel) error {
	if !mode.Valid() {
		return fmt.Errorf("profile: noise mode %d is invalid", uint8(mode))
	}
	if !level.Valid() {
		return fmt.Errorf("profile: ANC level %d is invalid", uint8(level))
	}
	return nil
}
