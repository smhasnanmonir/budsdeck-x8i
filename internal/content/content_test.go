package content

import (
	"strings"
	"testing"

	"budsdeck/internal/profile"
)

func TestEveryProfileOptionHasCopy(t *testing.T) {
	if len(NoiseModes) != len(profile.NoiseModes) {
		t.Errorf("noise copy count %d, profile has %d", len(NoiseModes), len(profile.NoiseModes))
	}
	seenNoise := map[profile.NoiseMode]bool{}
	for _, m := range NoiseModes {
		if seenNoise[m.Mode] {
			t.Errorf("duplicate noise copy for %v", m.Mode)
		}
		seenNoise[m.Mode] = true
		assertCopy(t, "noise "+m.Label, m.Label, m.Icon, m.Description)
	}
	for _, mode := range profile.NoiseModes {
		if !seenNoise[mode] {
			t.Errorf("noise mode %v has no copy", mode)
		}
	}

	if len(ANCLevels) != len(profile.ANCLevels) {
		t.Errorf("ANC copy count %d, profile has %d", len(ANCLevels), len(profile.ANCLevels))
	}
	for i, level := range profile.ANCLevels {
		if ANCLevels[i].Level != level {
			t.Errorf("ANC copy order mismatch at %d: %v vs %v", i, ANCLevels[i].Level, level)
		}
		assertCopy(t, "anc "+ANCLevels[i].Label, ANCLevels[i].Label, ANCLevels[i].Description)
	}

	if len(SwitchOrder) != len(profile.AllSwitches) {
		t.Errorf("switch copy count %d, profile has %d", len(SwitchOrder), len(profile.AllSwitches))
	}
	for i, id := range profile.AllSwitches {
		if SwitchOrder[i].ID != id {
			t.Errorf("switch copy order mismatch: %v vs %v", SwitchOrder[i].ID, id)
		}
		assertCopy(t, "switch "+SwitchOrder[i].Title, SwitchOrder[i].Title, SwitchOrder[i].Icon, SwitchOrder[i].Description)
		if SwitchOrder[i].Effect == "" {
			t.Errorf("switch %v has no toast effect", id)
		}
	}

	if len(HoldModes) != len(profile.HoldModeList) {
		t.Errorf("hold mode copy count %d, profile has %d", len(HoldModes), len(profile.HoldModeList))
	}
	for i, mode := range profile.HoldModeList {
		if HoldModes[i].Mode != mode {
			t.Errorf("hold mode copy order mismatch: %v vs %v", HoldModes[i].Mode, mode)
		}
		assertCopy(t, "hold "+HoldModes[i].Title, HoldModes[i].Title, HoldModes[i].Description)
	}

	for _, g := range profile.AllGestures {
		options := GestureOptions(g)
		allowed := g.Options()
		if len(options) != len(allowed) {
			t.Errorf("%s: %d copy options, profile allows %d", g.Name(), len(options), len(allowed))
			continue
		}
		seen := map[uint32]bool{}
		for i, opt := range options {
			if opt.Value != allowed[i] {
				t.Errorf("%s: option %d value %d, profile expects %d", g.Name(), i, opt.Value, allowed[i])
			}
			if seen[opt.Value] {
				t.Errorf("%s: duplicate option %d", g.Name(), opt.Value)
			}
			seen[opt.Value] = true
			assertCopy(t, g.Name()+" "+opt.Label, opt.Label, opt.Description)
		}
		for _, v := range allowed {
			if labels := GestureOptionTitle(g, v); labels == "Unknown" {
				t.Errorf("%s: value %d has no title", g.Name(), v)
			}
		}
		if got := GestureOptionTitle(g, 99); got != "Unknown" {
			t.Errorf("%s: unknown value title = %q", g.Name(), got)
		}
	}

	if len(TapGroups) != 2 {
		t.Fatalf("TapGroups = %d, want 2", len(TapGroups))
	}
	if TapGroups[0].Left != profile.GestureTap2Left || TapGroups[0].Right != profile.GestureTap2Right {
		t.Errorf("first tap group settings = %v/%v", TapGroups[0].Left, TapGroups[0].Right)
	}
	if TapGroups[1].Left != profile.GestureTap3Left || TapGroups[1].Right != profile.GestureTap3Right {
		t.Errorf("second tap group settings = %v/%v", TapGroups[1].Left, TapGroups[1].Right)
	}
	if len(HoldActions) != 2 || HoldActions[0].Value != profile.HoldNoiseControl || HoldActions[1].Value != profile.HoldNone {
		t.Errorf("HoldActions = %+v", HoldActions)
	}
}

func TestContentQuality(t *testing.T) {
	// No empty or whitespace-padded strings in the big copy table.
	values := []string{
		AppName, Tagline, HomeTitle, HomeSubtitle, FindTitle, FindSubtitle, ShortcutsTitle, ShortcutsSubtitle,
		SettingsTitle, SettingsSubtitle, ConnectTitle, ConnectSubtitle, FindInfoTitle, FindInfoBody,
		BannerNotConfirmedBody, BannerRejectedTitle, BannerReconnectingBody, ShortcutsHoldModesHint,
	}
	for _, s := range values {
		if strings.TrimSpace(s) == "" {
			t.Error("empty copy constant")
		}
		if strings.TrimSpace(s) != s {
			t.Errorf("copy has surrounding whitespace: %q", s)
		}
	}
	// Nav items are complete and have unique ids, labels and shortcut digits.
	if len(Nav) != 4 {
		t.Fatalf("Nav has %d items, want 4", len(Nav))
	}
	ids, labels, keys := map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, n := range Nav {
		if n.ID == "" || n.Label == "" || n.Caption == "" || n.Shortcut == "" {
			t.Errorf("incomplete nav item %+v", n)
		}
		if ids[n.ID] || labels[n.Label] || keys[n.Shortcut] {
			t.Errorf("duplicate nav item %+v", n)
		}
		ids[n.ID], labels[n.Label], keys[n.Shortcut] = true, true, true
	}
	// Switch descriptions keep the mutex warnings from the official app.
	for _, text := range []string{"adaptive anc and dynamic bass", "adaptive anc and spatial surround sound", "spatial surround sound and dynamic bass"} {
		found := false
		for _, s := range SwitchOrder {
			if strings.Contains(strings.ToLower(s.Description), text) {
				found = true
			}
		}
		if !found {
			t.Errorf("no switch description mentions %q", text)
		}
	}
}

func TestSummariesAndHints(t *testing.T) {
	if got := NoiseSummary(profile.NoiseState{Mode: profile.NoiseCancelling, Level: profile.LevelUltra}); got != "Noise cancelling · Ultra" {
		t.Errorf("noise summary = %q", got)
	}
	if got := NoiseSummary(profile.NoiseState{Mode: profile.NoiseOff, Level: profile.LevelUltra}); got != "Off" {
		t.Errorf("off summary = %q", got)
	}
	if got := SwitchTitles([]profile.SwitchID{profile.SwitchAdaptiveANC, profile.SwitchDynamicBass}); got != "Adaptive ANC and Dynamic bass" {
		t.Errorf("two titles = %q", got)
	}
	if got := SwitchTitles([]profile.SwitchID{profile.SwitchSpatial, profile.SwitchDynamicBass, profile.SwitchAdaptiveANC}); got != "Spatial surround sound, Dynamic bass and Adaptive ANC" {
		t.Errorf("three titles = %q", got)
	}
	if got := SwitchTitles(nil); got != "" {
		t.Errorf("empty titles = %q", got)
	}
	if got := BlockedByHint([]profile.SwitchID{profile.SwitchAdaptiveANC}); got != "Turn off Adaptive ANC first." {
		t.Errorf("blocked hint = %q", got)
	}
	if got := BlockedByHint(nil); got != "" {
		t.Errorf("empty blocked hint = %q", got)
	}
	if got := HoldCycleSummary(profile.HoldAll); got != "Noise cancelling → Off → Awareness" {
		t.Errorf("hold summary = %q", got)
	}
	if got := HoldCycleSummary(profile.HoldOff | profile.HoldAwareness); got != "Off → Awareness" {
		t.Errorf("pair summary = %q", got)
	}
	if got := HoldCycleSummary(0); got != "None selected" {
		t.Errorf("empty hold summary = %q", got)
	}
	if got := HoldModeTitle(profile.HoldANC); got != "Noise cancelling" {
		t.Errorf("hold title = %q", got)
	}
	if got := GestureOptionTitle(profile.GestureTap2Left, profile.Tap2PlayPause); got != "Play / Pause" {
		t.Errorf("tap2 option = %q", got)
	}
	if got := GestureOptionTitle(profile.GestureTap3Right, profile.Tap3Next); got != "Next track" {
		t.Errorf("tap3 option = %q", got)
	}
	if got := GestureToast(profile.GestureTap2Left, profile.Tap2Next); !strings.Contains(got, "Left earbud") || !strings.Contains(got, "Next track") {
		t.Errorf("gesture toast = %q", got)
	}
	if got := GestureToast(profile.GestureHold, profile.HoldNone); !strings.Contains(got, "None") {
		t.Errorf("hold toast = %q", got)
	}
	if got := SwitchToast(profile.SwitchGameMode, true); !strings.Contains(got, "turned on") {
		t.Errorf("switch toast = %q", got)
	}
	if got := SwitchToast(profile.SwitchGameMode, false); !strings.Contains(got, "turned off") {
		t.Errorf("switch toast off = %q", got)
	}
}

func assertCopy(t *testing.T, name string, parts ...string) {
	t.Helper()
	for _, p := range parts {
		if strings.TrimSpace(p) == "" {
			t.Errorf("%s: missing required copy field", name)
		}
		if strings.TrimSpace(p) != p {
			t.Errorf("%s: copy %q has surrounding whitespace", name, p)
		}
	}
}
