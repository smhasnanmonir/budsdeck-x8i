package profile

import "fmt"

// HoldModes is a bit set of the noise modes included in the press-and-hold
// cycle. The X8i only defines pairs and the full three-mode set, so a cycle
// with fewer than two modes is invalid.
type HoldModes uint8

const (
	HoldANC       HoldModes = 1 << 0
	HoldOff       HoldModes = 1 << 1
	HoldAwareness HoldModes = 1 << 2
	HoldAll       HoldModes = HoldANC | HoldOff | HoldAwareness
)

// HoldModeList lists the modes in cycle order.
var HoldModeList = []HoldModes{HoldANC, HoldOff, HoldAwareness}

// Hold cycle wire values.
const (
	CycleANCAndOff       uint8 = 1
	CycleAllThree        uint8 = 2
	CycleANCAndAwareness uint8 = 3
	CycleOffAndAwareness uint8 = 4
)

// HoldCycleValue maps a mode bit set to the wire value, reporting false for
// sets the protocol does not define (fewer than two modes, or unknown bits).
func HoldCycleValue(bits HoldModes) (uint8, bool) {
	switch bits {
	case HoldANC | HoldOff:
		return CycleANCAndOff, true
	case HoldAll:
		return CycleAllThree, true
	case HoldANC | HoldAwareness:
		return CycleANCAndAwareness, true
	case HoldOff | HoldAwareness:
		return CycleOffAndAwareness, true
	default:
		return 0, false
	}
}

// HoldModesFromValue maps a wire cycle value to its modes.
func HoldModesFromValue(v uint8) (HoldModes, bool) {
	switch v {
	case CycleANCAndOff:
		return HoldANC | HoldOff, true
	case CycleAllThree:
		return HoldAll, true
	case CycleANCAndAwareness:
		return HoldANC | HoldAwareness, true
	case CycleOffAndAwareness:
		return HoldOff | HoldAwareness, true
	default:
		return 0, false
	}
}

// Has reports whether the cycle includes mode.
func (m HoldModes) Has(mode HoldModes) bool { return m&mode == mode }

// Count returns how many modes the cycle includes.
func (m HoldModes) Count() int {
	n := 0
	for _, mode := range HoldModeList {
		if m.Has(mode) {
			n++
		}
	}
	return n
}

// Valid reports whether m is a cycle the protocol defines.
func (m HoldModes) Valid() bool {
	_, ok := HoldCycleValue(m)
	return ok
}

// CanToggle reports whether toggling mode would leave a valid cycle.
func (m HoldModes) CanToggle(mode HoldModes) bool {
	next := m ^ mode
	_, ok := HoldCycleValue(next)
	return ok
}

// Toggle flips one mode in the cycle, refusing results the protocol cannot
// express (a single remaining mode).
func (m HoldModes) Toggle(mode HoldModes) (HoldModes, error) {
	if mode == 0 || mode&HoldAll != mode {
		return m, fmt.Errorf("profile: unknown hold mode %d", mode)
	}
	next := m ^ mode
	if _, ok := HoldCycleValue(next); !ok {
		return m, ErrMinHoldModes
	}
	return next, nil
}

// HoldCycleFromModes validates that bits map to a wire value.
func ValidateHoldCycle(bits HoldModes) error {
	if _, ok := HoldCycleValue(bits); !ok {
		return fmt.Errorf("profile: %d modes (0x%X) is not a valid press-and-hold cycle", bits.Count(), uint8(bits))
	}
	return nil
}
