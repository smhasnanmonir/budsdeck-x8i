package content

import (
	"strings"

	"budsdeck/internal/earbuds"
	"budsdeck/internal/profile"
)

// GestureGroupCopy describes one pair of editable rows (left and right).
type GestureGroupCopy struct {
	Title      string
	ShortTitle string
	Left       profile.GestureSetting
	Right      profile.GestureSetting
}

// TapGroups are the two editable tap groups, in display order.
var TapGroups = []GestureGroupCopy{
	{Title: "Tap twice while not on a call", ShortTitle: "Double-tap", Left: profile.GestureTap2Left, Right: profile.GestureTap2Right},
	{Title: "Tap three times while not on a call", ShortTitle: "Triple-tap", Left: profile.GestureTap3Left, Right: profile.GestureTap3Right},
}

// HoldActions are the two choices for "Press for 2s while not on a call".
var HoldActions = []Option[uint32]{
	{Value: profile.HoldNoiseControl, Label: "Noise control", Description: "Cycle through the noise control modes picked below."},
	{Value: profile.HoldNone, Label: "None", Description: "Do nothing when you press and hold."},
}

// HoldActionTitle returns the label for the press-and-hold action value.
func HoldActionTitle(value uint32) string {
	for _, o := range HoldActions {
		if o.Value == value {
			return o.Label
		}
	}
	return "None"
}

// Tap2Options is the copy for tap-twice values.
var Tap2Options = []Option[uint32]{
	{profile.Tap2Assistant, "Voice assistant", "Ask your phone's assistant"},
	{profile.Tap2PlayPause, "Play / Pause", "Start or pause playback"},
	{profile.Tap2Next, "Next track", "Skip to the next song"},
	{profile.Tap2Previous, "Previous track", "Go back to the previous song"},
	{profile.Tap2None, "None", "Ignore double-taps"},
}

// Tap3Options is the copy for tap-three values.
var Tap3Options = []Option[uint32]{
	{profile.Tap3Next, "Next track", "Skip to the next song"},
	{profile.Tap3Previous, "Previous track", "Go back to the previous song"},
	{profile.Tap3None, "None", "Ignore triple-taps"},
}

// GestureOptions returns the allowed choices for a shortcut setting, in the
// X8i's order.
func GestureOptions(g profile.GestureSetting) []Option[uint32] {
	switch g {
	case profile.GestureTap2Left, profile.GestureTap2Right:
		return Tap2Options
	case profile.GestureTap3Left, profile.GestureTap3Right:
		return Tap3Options
	default:
		return HoldActions
	}
}

// GestureOptionTitle returns the label for one value of a shortcut setting.
func GestureOptionTitle(g profile.GestureSetting, value uint32) string {
	for _, o := range GestureOptions(g) {
		if o.Value == value {
			return o.Label
		}
	}
	return "Unknown"
}

// GestureRowHeading names a voice or side ("Left" / "Right").
func GestureRowHeading(g profile.GestureSetting) string {
	switch g {
	case profile.GestureTap2Left, profile.GestureTap3Left:
		return ShortcutsLeft
	case profile.GestureTap2Right, profile.GestureTap3Right:
		return ShortcutsRight
	default:
		return "Press and hold"
	}
}

// GestureAccessLabel is the accessible name of a shortcut dropdown, for
// example "Left earbud, Double-tap".
func GestureAccessLabel(g profile.GestureSetting) string {
	if g == profile.GestureHold {
		return "Press and hold action"
	}
	return GestureRowHeading(g) + " earbud, " + GestureRowSub(g)
}

// GestureRowSub returns the small descriptor next to a row heading.
func GestureRowSub(g profile.GestureSetting) string {
	switch g {
	case profile.GestureTap2Left, profile.GestureTap2Right:
		return "Double-tap"
	case profile.GestureTap3Left, profile.GestureTap3Right:
		return "Triple-tap"
	default:
		return "Hold for 2s"
	}
}

// GestureToast is the success toast after a shortcut is confirmed.
func GestureToast(g profile.GestureSetting, value uint32) string {
	if g == profile.GestureHold {
		if value == profile.HoldNone {
			return "Press and hold set to None — confirmed by earbuds"
		}
		return "Press and hold set to Noise control — confirmed by earbuds"
	}
	head := GestureRowHeading(g) + " earbud"
	return head + " · " + GestureRowSub(g) + " → " + GestureOptionTitle(g, value) + " — confirmed by earbuds"
}

// HoldCycleToast is the success toast after a press-and-hold cycle change.
func HoldCycleToast(bits profile.HoldModes) string {
	return "Hold cycle: " + HoldCycleSummary(bits) + " — confirmed by earbuds"
}

// SideLabel returns "Left earbud" or "Right earbud".
func SideLabel(side earbuds.Side) string {
	if side == earbuds.SideRight {
		return "Right earbud"
	}
	return "Left earbud"
}

// RingToast is the success toast after a ring state is confirmed.
func RingToast(side earbuds.Side, ring bool) string {
	if ring {
		return "Ringing " + strings.ToLower(SideLabel(side)) + " — confirmed by earbuds"
	}
	return "Ring stopped — confirmed by earbuds"
}

// DualToast is the success toast after dual connection is confirmed.
func DualToast(on bool) string {
	if on {
		return "Dual connection turned on — confirmed by earbuds"
	}
	return "Dual connection turned off — confirmed by earbuds"
}

// HoldCycleSummary returns the modes in a cycle separated by arrows, for
// example "Noise cancelling → Off → Awareness".
func HoldCycleSummary(bits profile.HoldModes) string {
	var parts []string
	for _, m := range HoldModes {
		if bits.Has(m.Mode) {
			parts = append(parts, m.Title)
		}
	}
	if len(parts) == 0 {
		return "None selected"
	}
	return strings.Join(parts, " → ")
}
