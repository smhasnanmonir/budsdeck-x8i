package profile

import (
	"fmt"

	"budsdeck/internal/protocol"
)

// SwitchID identifies one boolean device setting handled by the property engine.
type SwitchID uint8

const (
	SwitchSpatial SwitchID = iota
	SwitchDynamicBass
	SwitchGameMode
	SwitchAdaptiveANC
)

// AllSwitches lists the switches in display order.
var AllSwitches = []SwitchID{SwitchSpatial, SwitchDynamicBass, SwitchGameMode, SwitchAdaptiveANC}

var switchProps = [4]protocol.PropertyID{
	{Service: 4, Property: 0}, // spatial surround sound
	{Service: 4, Property: 1}, // dynamic bass
	{Service: 4, Property: 2}, // game mode
	{Service: 4, Property: 3}, // adaptive ANC
}

// switchNames are machine labels for logs and errors. User-facing copy lives
// in package content.
var switchNames = [4]string{"spatial", "dynamic-bass", "game-mode", "adaptive-anc"}

// switchConflicts is the mutex table from the X8i product data. Game mode can
// be combined with anything.
var switchConflicts = [4][]SwitchID{
	{SwitchAdaptiveANC, SwitchDynamicBass},
	{SwitchAdaptiveANC, SwitchSpatial},
	{},
	{SwitchSpatial, SwitchDynamicBass},
}

// Valid reports whether id is a known switch.
func (id SwitchID) Valid() bool { return id <= SwitchAdaptiveANC }

// Name returns a stable machine label.
func (id SwitchID) Name() string {
	if id.Valid() {
		return switchNames[id]
	}
	return fmt.Sprintf("switch(%d)", uint8(id))
}

// Property returns the X8i property address (service 4).
func (id SwitchID) Property() protocol.PropertyID {
	if !id.Valid() {
		return protocol.PropertyID{}
	}
	return switchProps[id]
}

// Conflicts lists switches that cannot be on together with id.
func (id SwitchID) Conflicts() []SwitchID {
	if !id.Valid() {
		return nil
	}
	return switchConflicts[id]
}

// SwitchStates is a confirmed snapshot of the four boolean switches.
type SwitchStates struct {
	Spatial     bool
	DynamicBass bool
	GameMode    bool
	AdaptiveANC bool
}

// On reads a switch value.
func (s SwitchStates) On(id SwitchID) bool {
	switch id {
	case SwitchSpatial:
		return s.Spatial
	case SwitchDynamicBass:
		return s.DynamicBass
	case SwitchGameMode:
		return s.GameMode
	case SwitchAdaptiveANC:
		return s.AdaptiveANC
	default:
		return false
	}
}

// With returns a copy with one switch set.
func (s SwitchStates) With(id SwitchID, on bool) SwitchStates {
	switch id {
	case SwitchSpatial:
		s.Spatial = on
	case SwitchDynamicBass:
		s.DynamicBass = on
	case SwitchGameMode:
		s.GameMode = on
	case SwitchAdaptiveANC:
		s.AdaptiveANC = on
	}
	return s
}

// ActiveConflicts lists the switches currently on that block id.
func (s SwitchStates) ActiveConflicts(id SwitchID) []SwitchID {
	if !id.Valid() {
		return nil
	}
	var out []SwitchID
	for _, other := range id.Conflicts() {
		if s.On(other) {
			out = append(out, other)
		}
	}
	return out
}

// CanTurnOn reports whether id may be switched on from s.
func (s SwitchStates) CanTurnOn(id SwitchID) bool {
	return id.Valid() && len(s.ActiveConflicts(id)) == 0
}

// SwitchValue converts a switch state into its uint32 property value.
func SwitchValue(on bool) uint32 {
	if on {
		return 1
	}
	return 0
}

// ParseSwitchValue accepts only 0 and 1 from the earbuds.
func ParseSwitchValue(v uint32) (bool, error) {
	switch v {
	case 0:
		return false, nil
	case 1:
		return true, nil
	default:
		return false, fmt.Errorf("profile: switch value %d is not 0 or 1", v)
	}
}

// ValidateSwitchChange checks a requested change against the mutex rules.
// Turning a switch off is always allowed; turning one on is refused while any
// conflicting switch is on.
func ValidateSwitchChange(s SwitchStates, id SwitchID, on bool) error {
	if !id.Valid() {
		return fmt.Errorf("profile: unknown switch %d", uint8(id))
	}
	if !on {
		return nil
	}
	if blockers := s.ActiveConflicts(id); len(blockers) > 0 {
		return &ConflictError{ID: id, Blockers: blockers}
	}
	return nil
}
