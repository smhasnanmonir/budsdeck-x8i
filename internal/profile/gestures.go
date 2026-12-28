package profile

import (
	"fmt"

	"budsdeck/internal/protocol"
)

// GestureSetting identifies one configurable shortcut property.
type GestureSetting uint8

const (
	GestureTap2Left GestureSetting = iota
	GestureTap2Right
	GestureTap3Left
	GestureTap3Right
	GestureHold
)

// AllGestures lists every configurable shortcut.
var AllGestures = []GestureSetting{
	GestureTap2Left, GestureTap2Right, GestureTap3Left, GestureTap3Right, GestureHold,
}

// Option values. The same number means different things for different
// settings (0 is Voice assistant for tap-twice, but Next track for tap-three).
const (
	Tap2Assistant uint32 = 0
	Tap2PlayPause uint32 = 1
	Tap2Next      uint32 = 2
	Tap2Previous  uint32 = 3
	Tap2None      uint32 = 4

	Tap3Next     uint32 = 0
	Tap3Previous uint32 = 1
	Tap3None     uint32 = 2

	HoldNoiseControl uint32 = 0
	HoldNone         uint32 = 1
)

var gestureProps = [5]protocol.PropertyID{
	{Service: 5, Property: 2}, // double-tap left
	{Service: 5, Property: 3}, // double-tap right
	{Service: 5, Property: 5}, // triple-tap left
	{Service: 5, Property: 6}, // triple-tap right
	{Service: 6, Property: 1}, // press and hold
}

var gestureNames = [5]string{"tap2-left", "tap2-right", "tap3-left", "tap3-right", "hold"}

var gestureOptions = [5][]uint32{
	{Tap2Assistant, Tap2PlayPause, Tap2Next, Tap2Previous, Tap2None},
	{Tap2Assistant, Tap2PlayPause, Tap2Next, Tap2Previous, Tap2None},
	{Tap3Next, Tap3Previous, Tap3None},
	{Tap3Next, Tap3Previous, Tap3None},
	{HoldNoiseControl, HoldNone},
}

// Valid reports whether g is a configurable shortcut.
func (g GestureSetting) Valid() bool { return g <= GestureHold }

// Name returns a stable machine label.
func (g GestureSetting) Name() string {
	if g.Valid() {
		return gestureNames[g]
	}
	return fmt.Sprintf("gesture(%d)", uint8(g))
}

// Property returns the X8i property address for this shortcut.
func (g GestureSetting) Property() protocol.PropertyID {
	if !g.Valid() {
		return protocol.PropertyID{}
	}
	return gestureProps[g]
}

// Options returns the values the X8i accepts for this shortcut, in display
// order. The returned slice must not be modified.
func (g GestureSetting) Options() []uint32 {
	if !g.Valid() {
		return nil
	}
	return gestureOptions[g]
}

// OptionValid reports whether v is accepted for this shortcut.
func (g GestureSetting) OptionValid(v uint32) bool {
	for _, opt := range g.Options() {
		if opt == v {
			return true
		}
	}
	return false
}

// GestureStates is a confirmed snapshot of every configurable shortcut.
type GestureStates struct {
	Tap2Left  uint32
	Tap2Right uint32
	Tap3Left  uint32
	Tap3Right uint32
	Hold      uint32
}

// Value reads one shortcut value.
func (s GestureStates) Value(g GestureSetting) uint32 {
	switch g {
	case GestureTap2Left:
		return s.Tap2Left
	case GestureTap2Right:
		return s.Tap2Right
	case GestureTap3Left:
		return s.Tap3Left
	case GestureTap3Right:
		return s.Tap3Right
	case GestureHold:
		return s.Hold
	default:
		return 0
	}
}

// With returns a copy with one shortcut set.
func (s GestureStates) With(g GestureSetting, v uint32) GestureStates {
	switch g {
	case GestureTap2Left:
		s.Tap2Left = v
	case GestureTap2Right:
		s.Tap2Right = v
	case GestureTap3Left:
		s.Tap3Left = v
	case GestureTap3Right:
		s.Tap3Right = v
	case GestureHold:
		s.Hold = v
	}
	return s
}

// ValidateGesture checks a requested shortcut value for its setting.
func ValidateGesture(g GestureSetting, v uint32) error {
	if !g.Valid() {
		return fmt.Errorf("profile: unknown gesture setting %d", uint8(g))
	}
	if !g.OptionValid(v) {
		return fmt.Errorf("profile: value %d is not allowed for %s", v, g.Name())
	}
	return nil
}
