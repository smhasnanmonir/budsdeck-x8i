// Package earbuds holds the confirmed state of the X8i as the app knows it.
// Values only enter a State after the earbuds reported them; nothing here is
// optimistic.
package earbuds

import (
	"fmt"

	"budsdeck/internal/profile"
)

// Battery holds the tag-2 percentage triplet. A zero means the earbuds did
// not report that slot (for example an earbud resting in the case); the UI
// presents zero as "not reporting" rather than an empty battery.
type Battery struct {
	Left  uint8
	Right uint8
	Case  uint8
}

// Find reports which earbuds are ringing.
type Find struct {
	Left  bool
	Right bool
}

// Side selects one earbud, for Find.
type Side uint8

const (
	SideLeft  Side = 1
	SideRight Side = 2
)

// Valid reports whether s is left or right.
func (s Side) Valid() bool { return s == SideLeft || s == SideRight }

// Wire returns the protocol value for the side (1 left, 2 right).
func (s Side) Wire() (uint8, bool) {
	if !s.Valid() {
		return 0, false
	}
	return uint8(s), true
}

// Name returns a stable machine label.
func (s Side) Name() string {
	switch s {
	case SideLeft:
		return "left"
	case SideRight:
		return "right"
	default:
		return fmt.Sprintf("side(%d)", uint8(s))
	}
}

// State is a complete confirmed snapshot of the earbuds.
type State struct {
	Battery  Battery
	Noise    profile.NoiseState
	Switches profile.SwitchStates
	Dual     bool
	Gestures profile.GestureStates
	Hold     profile.HoldModes
	Find     Find
}

// Valid checks every field against the X8i's allowed values.
func (s State) Valid() error {
	for name, v := range map[string]uint8{"left": s.Battery.Left, "right": s.Battery.Right, "case": s.Battery.Case} {
		if v > 100 {
			return fmt.Errorf("earbuds: battery %s = %d%% is out of range", name, v)
		}
	}
	if err := profile.ValidateNoise(s.Noise.Mode, s.Noise.Level); err != nil {
		return fmt.Errorf("earbuds: %w", err)
	}
	if err := profile.ValidateHoldCycle(s.Hold); err != nil {
		return fmt.Errorf("earbuds: %w", err)
	}
	for _, g := range profile.AllGestures {
		if err := profile.ValidateGesture(g, s.Gestures.Value(g)); err != nil {
			return fmt.Errorf("earbuds: %w", err)
		}
	}
	return nil
}
