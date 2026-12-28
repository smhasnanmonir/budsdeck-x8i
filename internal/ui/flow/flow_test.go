package flow

import (
	"context"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"budsdeck/internal/app"
	"budsdeck/internal/content"
	"budsdeck/internal/profile"
	"budsdeck/internal/transport"
	"budsdeck/internal/transport/demo"
)

func TestConnectScreenListsDevicesAndOpensDemo(t *testing.T) {
	a, _ := newUIApp(t, nil, app.Options{NoToasts: true})
	tt := mount(t, a, false)
	for _, want := range []string{
		content.ConnectTitle, content.ConnectDemoTitle,
		"HONOR CHOICE Earbuds X8i", "Recommended", "Connected now",
		"12:34:••:••:9A:BC", content.ConnectOtherNote, content.ConnectFootNote,
	} {
		if !tt.HasText(want) {
			t.Errorf("connect screen missing %q", want)
		}
	}
	if tt.HasText("Work Headphones") {
		t.Error("non-X8i devices should be hidden until Show other paired devices is clicked")
	}
	noUntracked(t, tt)

	// Scan again goes through discovery and keeps the list.
	if err := tt.Click("Scan again"); err != nil {
		t.Fatalf("click Scan again: %v", err)
	}
	tt.Frame()
	if len(a.UI.Devices.Peek()) != 2 || a.UI.Scanning.Peek() {
		t.Fatalf("after scan: devices=%d scanning=%v", len(a.UI.Devices.Peek()), a.UI.Scanning.Peek())
	}
	noUntracked(t, tt)

	// Other paired devices stay behind a toggle, then offer a plain Connect.
	if err := tt.Click("Show other paired devices (1)"); err != nil {
		t.Fatalf("show other devices: %v", err)
	}
	tt.Frame()
	if !tt.HasText("Work Headphones") {
		t.Error("Work Headphones not shown after expanding")
	}

	// A non-recommended device offers a plain Connect button.
	if err := tt.Click("Connect to Work Headphones"); err != nil {
		t.Fatalf("click non-recommended connect: %v", err)
	}
	tt.Frame()
	// The noop dialer returns ErrUnsupported, so the connect screen stays with a banner.
	if a.UI.Phase.Peek() != app.PhaseIdle {
		t.Fatalf("phase = %v after unsupported connect", a.UI.Phase.Peek())
	}
	if !tt.HasText(content.ConnectUnsupportedTitle) {
		t.Errorf("unsupported banner missing; banner=%+v", a.UI.Banner.Peek())
	}
	if err := tt.Click("Dismiss notification"); err != nil {
		t.Fatalf("dismiss banner: %v", err)
	}
	tt.Frame()
	if a.UI.Banner.Peek().Title != "" {
		t.Errorf("banner not dismissed: %+v", a.UI.Banner.Peek())
	}

	// Open demo lands on Home with the confirmed simulator state.
	if err := tt.Click("Open demo"); err != nil {
		t.Fatalf("click Open demo: %v", err)
	}
	tt.Frame()
	if a.UI.Phase.Peek() != app.PhaseConnected || a.UI.Mode.Peek() != app.ModeDemo || a.UI.Page.Peek() != app.PageHome {
		t.Fatalf("after demo: phase=%v mode=%v page=%v", a.UI.Phase.Peek(), a.UI.Mode.Peek(), a.UI.Page.Peek())
	}
	for _, want := range []string{
		content.HomeTitle, content.HomeNoiseTitle, "HONOR CHOICE Earbuds X8i",
		"50%", "60%", "80%", "Noise cancelling · Ultra", content.HomeNoiseDepth,
		"Demo mode", "BudsDeck",
	} {
		if !tt.HasText(want) {
			t.Errorf("home missing %q", want)
		}
	}
	// Hidden-below-fold cards are still in the tree until scrolled; texts exist.
	if !tt.HasText("Spatial audio") {
		t.Errorf("spatial card missing on Home")
	}
	noUntracked(t, tt)
}

func TestHomeNoiseFlow(t *testing.T) {
	a, d := newUIApp(t, nil, app.Options{NoToasts: true})
	tt := mountDemo(t, a)

	// Switch to Off: sends [mode, level] and confirms through the read-back.
	if err := tt.Click("Off"); err != nil {
		t.Fatalf("click Off: %v", err)
	}
	tt.Frame()
	if got := a.UI.State.Peek().Noise; got.Mode != profile.NoiseOff || got.Level != profile.LevelUltra {
		t.Fatalf("noise after Off = %+v", got)
	}
	if got := d.Snapshot().Noise; got.Mode != uint8(profile.NoiseOff) || got.Level != uint8(profile.LevelUltra) {
		t.Fatalf("demo noise after Off = %+v", got)
	}
	if !tt.HasText("Off") {
		t.Error("summary should say Off")
	}

	// ANC depth chips are disabled while noise control is Off.
	if err := tt.Click("Moderate"); err == nil {
		// A disabled chip takes no clicks; Tester should not deliver one.
		if a.UI.State.Peek().Noise.Level == profile.LevelModerate {
			t.Fatal("disabled ANC depth chip changed state")
		}
	}
	if a.UI.State.Peek().Noise.Level != profile.LevelUltra {
		t.Fatalf("level changed while mode was Off: %+v", a.UI.State.Peek().Noise)
	}

	// Awareness keeps the level; selecting Noise cancelling returns to Ultra.
	if err := tt.Click("Awareness"); err != nil {
		t.Fatalf("click Awareness: %v", err)
	}
	tt.Frame()
	if got := a.UI.State.Peek().Noise; got.Mode != profile.NoiseAwareness || got.Level != profile.LevelUltra {
		t.Fatalf("noise after Awareness = %+v", got)
	}
	if err := tt.Click("Noise cancelling"); err != nil {
		t.Fatalf("click Noise cancelling: %v", err)
	}
	tt.Frame()
	if got := a.UI.State.Peek().Noise; got.Mode != profile.NoiseCancelling || got.Level != profile.LevelUltra {
		t.Fatalf("noise after ANC = %+v", got)
	}

	// Now the depth chips are enabled.
	if err := tt.Click("Moderate"); err != nil {
		t.Fatalf("click Moderate: %v", err)
	}
	tt.Frame()
	if got := a.UI.State.Peek().Noise; got.Mode != profile.NoiseCancelling || got.Level != profile.LevelModerate {
		t.Fatalf("noise after Moderate = %+v", got)
	}
	if !tt.HasText("Noise cancelling · Moderate") {
		t.Error("summary did not update to Noise cancelling · Moderate")
	}
	if got := d.Snapshot().Noise; got.Mode != 1 || got.Level != 2 {
		t.Fatalf("demo final noise = %+v", got)
	}
	noUntracked(t, tt)
}

func TestHomeSpatialBlockedThenEnabled(t *testing.T) {
	a, d := newUIApp(t, nil, app.Options{NoToasts: true})
	tt := mountDemo(t, a)

	// Spatial starts off and its "On" option is blocked by Adaptive ANC.
	if a.UI.State.Peek().Switches.Spatial {
		t.Fatal("spatial should start off")
	}
	if !tt.HasText(content.HomeSpatialOpenSettings) {
		t.Error("blocked hint with Open Settings link missing")
	}
	onRadio, ok := tt.AccessByRole(ui.RoleRadio, "Spatial audio on")
	if !ok {
		t.Fatal("Spatial audio on radio not found")
	}
	if !onRadio.Disabled {
		t.Fatal("Spatial audio on should be disabled while Adaptive ANC is on")
	}

	// Follow the link to Settings (scroll it into view first), turn Adaptive ANC off.
	tt.Scroll(ui.Point{X: 700, Y: 500}, 0, 320)
	tt.Frame()
	if err := tt.Click("Open Settings"); err != nil {
		t.Fatalf("click Open Settings: %v", err)
	}
	tt.Frame()
	if a.UI.Page.Peek() != app.PageSettings {
		t.Fatalf("page = %v, want Settings", a.UI.Page.Peek())
	}
	if err := tt.Click("Adaptive ANC"); err != nil {
		t.Fatalf("click Adaptive ANC toggle: %v", err)
	}
	tt.Frame()
	if a.UI.State.Peek().Switches.AdaptiveANC {
		t.Fatal("Adaptive ANC still on")
	}

	// Back on Home, Spatial is no longer blocked.
	if err := tt.Click("Home"); err != nil {
		t.Fatalf("click Home: %v", err)
	}
	tt.Frame()
	onRadio, ok = tt.AccessByRole(ui.RoleRadio, "Spatial audio on")
	if !ok || onRadio.Disabled {
		t.Fatalf("Spatial audio on should be enabled: ok=%v disabled=%v", ok, onRadio.Disabled)
	}
	if tt.HasText(content.HomeSpatialOpenSettings) {
		t.Error("blocked hint still showing after Adaptive ANC was turned off")
	}
	tt.Scroll(ui.Point{X: 700, Y: 500}, 0, 320)
	tt.Frame()
	if err := tt.Click("Spatial audio on"); err != nil {
		t.Fatalf("click Spatial audio on: %v", err)
	}
	tt.Frame()
	if !a.UI.State.Peek().Switches.Spatial || !d.Snapshot().Switches.Spatial {
		t.Fatalf("spatial not on after click: app=%+v demo=%+v", a.UI.State.Peek().Switches, d.Snapshot().Switches)
	}
	onRadio, _ = tt.AccessByRole(ui.RoleRadio, "Spatial audio on")
	if !onRadio.Checked {
		t.Error("Spatial audio on radio should be checked")
	}
	noUntracked(t, tt)
}

func TestHomeBatteryUnreported(t *testing.T) {
	// A zero battery slot shows an em dash and "Not reporting" instead of 0%.
	tr := &zeroBatteryTransport{base: demo.New(demo.Options{})}
	a, _ := newUIApp(t, tr, app.Options{NoToasts: true})
	tt := mount(t, a, false)
	if err := tt.Click("Connect to HONOR CHOICE Earbuds X8i"); err != nil {
		t.Fatalf("connect live: %v", err)
	}
	tt.Frame()
	if a.UI.Phase.Peek() != app.PhaseConnected {
		t.Fatalf("live connect failed: phase=%v banner=%+v", a.UI.Phase.Peek(), a.UI.Banner.Peek())
	}
	if a.UI.State.Peek().Battery.Left != 0 || a.UI.State.Peek().Battery.Right != 60 {
		t.Fatalf("battery = %+v", a.UI.State.Peek().Battery)
	}
	if !tt.HasText("—") || !tt.HasText(content.HomeBatteryUnreported) {
		t.Errorf("unreported battery placeholder missing; texts=%q", tt.Texts())
	}
	if tt.HasExactText("0%") {
		t.Errorf("zero battery rendered as 0%%")
	}
	if !tt.HasText("60%") || !tt.HasText("80%") {
		t.Errorf("other battery values missing")
	}
	noUntracked(t, tt)
}

func TestSettingsMutexAndGameMode(t *testing.T) {
	a, d := newUIApp(t, nil, app.Options{NoToasts: true})
	tt := mountDemo(t, a)
	if err := tt.Click("Settings"); err != nil {
		t.Fatalf("click Settings: %v", err)
	}
	tt.Frame()

	// Spatial and Dynamic bass are blocked while Adaptive ANC is on.
	for _, name := range []string{"Spatial surround sound", "Dynamic bass"} {
		sw, ok := tt.AccessByRole(ui.RoleSwitch, name)
		if !ok {
			t.Fatalf("switch %q not found", name)
		}
		if !sw.Disabled || sw.Checked {
			t.Errorf("%s: disabled=%v checked=%v, want disabled and unchecked", name, sw.Disabled, sw.Checked)
		}
	}
	if !tt.HasText("Turn off Adaptive ANC first.") {
		t.Error("blocked hint for Adaptive ANC missing")
	}
	// Game mode works alongside Adaptive ANC.
	if err := tt.Click("Game mode"); err != nil {
		t.Fatalf("toggle Game mode: %v", err)
	}
	tt.Frame()
	if !a.UI.State.Peek().Switches.GameMode || !d.Snapshot().Switches.GameMode {
		t.Fatalf("game mode not on: app=%+v demo=%+v", a.UI.State.Peek().Switches, d.Snapshot().Switches)
	}
	sw, _ := tt.AccessByRole(ui.RoleSwitch, "Game mode")
	if !sw.Checked {
		t.Error("Game mode switch should read checked")
	}

	// Turn Adaptive ANC off, then Dynamic bass on: Spatial and Adaptive ANC lock.
	if err := tt.Click("Adaptive ANC"); err != nil {
		t.Fatalf("toggle Adaptive ANC: %v", err)
	}
	tt.Frame()
	if err := tt.Click("Dynamic bass"); err != nil {
		t.Fatalf("toggle Dynamic bass: %v", err)
	}
	tt.Frame()
	if !a.UI.State.Peek().Switches.DynamicBass {
		t.Fatalf("dynamic bass not on; banner=%+v", a.UI.Banner.Peek())
	}
	for _, name := range []string{"Spatial surround sound", "Adaptive ANC"} {
		sw, ok := tt.AccessByRole(ui.RoleSwitch, name)
		if !ok || !sw.Disabled {
			t.Errorf("%s should be disabled while Dynamic bass is on (ok=%v disabled=%v)", name, ok, sw.Disabled)
		}
	}
	if !tt.HasText("Turn off Dynamic bass first.") {
		t.Error("blocked hint for Dynamic bass missing")
	}
	// Game mode switch is still enabled.
	if sw, _ := tt.AccessByRole(ui.RoleSwitch, "Game mode"); sw.Disabled || !sw.Checked {
		t.Error("Game mode should stay enabled and checked")
	}

	// Dual connection toggles off and is confirmed.
	if err := tt.Click("Dual connection"); err != nil {
		t.Fatalf("toggle Dual connection: %v", err)
	}
	tt.Frame()
	if a.UI.State.Peek().Dual || d.Snapshot().Dual {
		t.Fatal("dual connection still on")
	}
	noUntracked(t, tt)
}

func TestShortcutsTapFlow(t *testing.T) {
	a, d := newUIApp(t, nil, app.Options{NoToasts: true})
	tt := mountDemo(t, a)
	if err := tt.Click("Shortcuts"); err != nil {
		t.Fatalf("click Shortcuts: %v", err)
	}
	tt.Frame()

	for _, want := range []string{
		content.ShortcutsTapCallWhen, content.ShortcutsTapCallWhat, content.ShortcutsFixedBadge,
		content.ShortcutsTapTwice, content.ShortcutsTapThree,
		"Play / Pause", "Previous track", "Next track", content.ShortcutsTapArtCaption,
	} {
		if !tt.HasText(want) {
			t.Errorf("tap tab missing %q", want)
		}
	}

	// Open the double-tap left dropdown and pick Next track.
	if err := tt.Click("Left earbud, Double-tap"); err != nil {
		t.Fatalf("open double-tap left: %v", err)
	}
	tt.Frame()
	for _, opt := range []string{"Voice assistant", "Play / Pause", "Next track", "Previous track", "None"} {
		if !tt.HasText(opt) {
			t.Errorf("double-tap menu missing %q", opt)
		}
	}
	if err := tt.Click("Next track"); err != nil {
		t.Fatalf("pick Next track: %v", err)
	}
	tt.Frame()
	if got := a.UI.State.Peek().Gestures.Tap2Left; got != profile.Tap2Next {
		t.Fatalf("tap2 left = %d, want Next (%d)", got, profile.Tap2Next)
	}
	if got := d.Snapshot().Gestures.Tap2Left; got != profile.Tap2Next {
		t.Fatalf("demo tap2 left = %d", got)
	}
	if a.UI.Page.Peek() != app.PageShortcuts {
		t.Fatalf("page changed after gesture edit: %v", a.UI.Page.Peek())
	}

	// Triple-tap left only offers the three allowed options.
	if err := tt.Click("Left earbud, Triple-tap"); err != nil {
		t.Fatalf("open triple-tap left: %v", err)
	}
	tt.Frame()
	if tt.HasText("Voice assistant") {
		t.Error("triple-tap menu offered Voice assistant")
	}
	if !tt.HasText("Previous track") || !tt.HasText("None") {
		t.Error("triple-tap menu missing allowed options")
	}
	if err := tt.Click("None"); err != nil {
		t.Fatalf("pick None: %v", err)
	}
	tt.Frame()
	if got := a.UI.State.Peek().Gestures.Tap3Left; got != profile.Tap3None {
		t.Fatalf("tap3 left = %d, want None (%d)", got, profile.Tap3None)
	}
	noUntracked(t, tt)
}

func TestShortcutsHoldFlow(t *testing.T) {
	a, d := newUIApp(t, nil, app.Options{NoToasts: true})
	tt := mountDemo(t, a)
	if err := tt.Click("Shortcuts"); err != nil {
		t.Fatalf("click Shortcuts: %v", err)
	}
	tt.Frame()
	if err := tt.Click("Press and hold"); err != nil {
		t.Fatalf("click Press and hold tab: %v", err)
	}
	tt.Frame()
	if a.UI.ShortcutTab.Peek() != 1 {
		t.Fatalf("shortcut tab = %d, want 1", a.UI.ShortcutTab.Peek())
	}
	for _, want := range []string{
		content.ShortcutsHoldCallWhen, content.ShortcutsHoldCallWhat, content.ShortcutsHoldRow,
		content.ShortcutsHoldModesTitle, "Noise cancelling", "Awareness",
		content.ShortcutsCyclePrefix + "Noise cancelling → Off → Awareness", content.ShortcutsHoldModesHint,
	} {
		if !tt.HasText(want) {
			t.Errorf("hold tab missing %q", want)
		}
	}
	// All three modes start checked.
	for _, name := range []string{"Noise cancelling", "Off", "Awareness"} {
		info, ok := tt.AccessByRole(ui.RoleCheckBox, name)
		if !ok || !info.Checked || info.Disabled {
			t.Errorf("%s: ok=%v checked=%v disabled=%v; want checked, enabled", name, ok, info.Checked, info.Disabled)
		}
	}

	// Choose None for the press-and-hold action.
	if err := tt.Click("Press and hold: None"); err != nil {
		t.Fatalf("select hold None: %v", err)
	}
	tt.Frame()
	if got := a.UI.State.Peek().Gestures.Hold; got != profile.HoldNone {
		t.Fatalf("hold action = %d, want None", got)
	}
	if err := tt.Click("Press and hold: Noise control"); err != nil {
		t.Fatalf("select hold Noise control: %v", err)
	}
	tt.Frame()
	if got := a.UI.State.Peek().Gestures.Hold; got != profile.HoldNoiseControl {
		t.Fatalf("hold action = %d, want Noise control", got)
	}

	// Uncheck Off -> cycle becomes ANC + Awareness.
	if err := tt.Click("Off"); err != nil {
		t.Fatalf("uncheck Off: %v", err)
	}
	tt.Frame()
	wantPair := profile.HoldANC | profile.HoldAwareness
	if got := a.UI.State.Peek().Hold; got != wantPair {
		t.Fatalf("hold = %b, want %b", got, wantPair)
	}
	if got := d.Snapshot().Hold; got != wantPair {
		t.Fatalf("demo hold = %b, want %b", got, wantPair)
	}
	if !tt.HasText(content.ShortcutsCyclePrefix + "Noise cancelling → Awareness") {
		t.Error("cycle summary did not update")
	}
	// With two modes left, the other two rows cannot be unchecked.
	for _, name := range []string{"Noise cancelling", "Awareness"} {
		info, ok := tt.AccessByRole(ui.RoleCheckBox, name)
		if !ok || !info.Checked || !info.Disabled {
			t.Errorf("%s: ok=%v checked=%v disabled=%v; want checked and disabled", name, ok, info.Checked, info.Disabled)
		}
	}
	_ = tt.Click("Awareness") // disabled: takes no input
	tt.Frame()
	if a.UI.State.Peek().Hold != wantPair {
		t.Fatalf("disabled checkbox changed hold: %b", a.UI.State.Peek().Hold)
	}
	// Re-check Off to return to all three.
	if err := tt.Click("Off"); err != nil {
		t.Fatalf("re-check Off: %v", err)
	}
	tt.Frame()
	if a.UI.State.Peek().Hold != profile.HoldAll || d.Snapshot().Hold != profile.HoldAll {
		t.Fatalf("hold = %b / demo %b, want all", a.UI.State.Peek().Hold, d.Snapshot().Hold)
	}
	noUntracked(t, tt)
}

func TestFindFlow(t *testing.T) {
	a, d := newUIApp(t, nil, app.Options{NoToasts: true})
	tt := mountDemo(t, a)

	// Navigate with the global shortcut Cmd/Ctrl+2.
	tt.Key(ui.Cmd, ui.Key2)
	tt.Frame()
	if a.UI.Page.Peek() != app.PageFind {
		t.Fatalf("Cmd+2 page = %v, want Find", a.UI.Page.Peek())
	}
	if !tt.HasText(content.FindInfoTitle) || !tt.HasText(content.FindInfoBody) {
		t.Error("find info note missing")
	}
	if !tt.HasText("Not ringing") {
		t.Error("idle status missing")
	}

	if err := tt.Click("Ring Left earbud"); err != nil {
		t.Fatalf("ring left: %v", err)
	}
	tt.Frame()
	if f := a.UI.State.Peek().Find; !f.Left || f.Right {
		t.Fatalf("find after left ring = %+v", f)
	}
	if f := d.Snapshot().Find; !f.Left || f.Right {
		t.Fatalf("demo find after left ring = %+v", f)
	}
	if !tt.HasText("Ringing") || tt.HasText(content.FindBothNote) {
		t.Error("single ringing state text wrong")
	}
	// The ring button became a stop button that still works while the pulse
	// animation runs.
	if err := tt.Click("Ring Right earbud"); err != nil {
		t.Fatalf("ring right: %v", err)
	}
	tt.Frame()
	if f := a.UI.State.Peek().Find; !f.Left || !f.Right {
		t.Fatalf("find after right ring = %+v", f)
	}
	if !tt.HasText(content.FindBothNote) {
		t.Error("both-ringing note missing")
	}
	tt.Advance(200 * time.Millisecond) // let the pulse animation tick
	if err := tt.Click("Stop ringing Left earbud"); err != nil {
		t.Fatalf("stop left: %v", err)
	}
	tt.Frame()
	if f := a.UI.State.Peek().Find; f.Left || !f.Right {
		t.Fatalf("find after stopping left = %+v", f)
	}
	if tt.HasText(content.FindBothNote) {
		t.Error("both-ringing note still visible")
	}
	if err := tt.Click("Stop ringing Right earbud"); err != nil {
		t.Fatalf("stop right: %v", err)
	}
	tt.Frame()
	if f := a.UI.State.Peek().Find; f.Left || f.Right || d.Snapshot().Find.Left || d.Snapshot().Find.Right {
		t.Fatalf("find not idle at the end: app=%+v demo=%+v", f, d.Snapshot().Find)
	}
	noUntracked(t, tt)
}

func TestKeyboardShortcutsAndSync(t *testing.T) {
	a, _ := newUIApp(t, nil, app.Options{NoToasts: true})
	tt := mountDemo(t, a)
	before := a.UI.SyncedAt.Peek()

	tt.Advance(3 * time.Minute)
	for key, page := range map[ui.Key]app.Page{
		ui.Key2: app.PageFind,
		ui.Key3: app.PageShortcuts,
		ui.Key4: app.PageSettings,
		ui.Key1: app.PageHome,
	} {
		tt.Key(ui.Cmd, key)
		tt.Frame()
		if got := a.UI.Page.Peek(); got != page {
			t.Errorf("Cmd+%v page = %v, want %v", key, got, page)
		}
	}
	tt.Key(ui.Cmd, ui.KeyR)
	tt.Frame()
	if got := a.UI.SyncedAt.Peek(); !got.After(before) {
		t.Errorf("Cmd+R did not refresh: synced at %v, was %v", got, before)
	}
	if len(a.UI.Pending.Peek()) != 0 {
		t.Errorf("pending after sync: %v", a.UI.Pending.Peek())
	}

	// Sidebar click navigation also works and shows the selected item.
	if err := tt.Click("Find earbuds"); err != nil {
		t.Fatalf("click sidebar Find earbuds: %v", err)
	}
	tt.Frame()
	if a.UI.Page.Peek() != app.PageFind {
		t.Errorf("sidebar click page = %v", a.UI.Page.Peek())
	}
	noUntracked(t, tt)
}

func TestToastsReportConfirmation(t *testing.T) {
	a, _ := newUIApp(t, nil, app.Options{NoToasts: false})
	tt := mount(t, a, false)
	if err := tt.Click("Open demo"); err != nil {
		t.Fatalf("open demo: %v", err)
	}
	tt.Frame()
	if !tt.HasText(content.ConnectDemoReady) {
		t.Errorf("connect toast missing; texts=%q", tt.Texts())
	}
	if err := tt.Click("Off"); err != nil {
		t.Fatalf("click Off: %v", err)
	}
	tt.Frame()
	if !tt.HasText("Off — confirmed by earbuds") {
		t.Errorf("confirmation toast missing; texts=%q", tt.Texts())
	}
	tt.Advance(6 * time.Second)
	if tt.HasText("Off — confirmed by earbuds") {
		t.Error("toast did not expire")
	}
	noUntracked(t, tt)
}

func TestBannerWhenWriteNotConfirmed(t *testing.T) {
	tt0 := &stubbornTransport{base: demo.New(demo.Options{})}
	a, _ := newUIApp(t, tt0, app.Options{NoToasts: true})
	tt := mount(t, a, false)
	// Connect to the live device (recommended) whose transport acks writes
	// without changing state.
	if err := tt.Click("Connect to HONOR CHOICE Earbuds X8i"); err != nil {
		t.Fatalf("click live connect: %v", err)
	}
	tt.Frame()
	if a.UI.Phase.Peek() != app.PhaseConnected || a.UI.Mode.Peek() != app.ModeLive {
		t.Fatalf("live connect failed: phase=%v mode=%v banner=%+v", a.UI.Phase.Peek(), a.UI.Mode.Peek(), a.UI.Banner.Peek())
	}
	if err := tt.Click("Settings"); err != nil {
		t.Fatalf("click Settings: %v", err)
	}
	tt.Frame()
	if err := tt.Click("Game mode"); err != nil {
		t.Fatalf("toggle Game mode: %v", err)
	}
	tt.Frame()
	if a.UI.State.Peek().Switches.GameMode {
		t.Fatal("UI claims game mode changed although earbuds never confirmed")
	}
	if a.UI.Banner.Peek().Title != content.BannerNotConfirmedTitle {
		t.Fatalf("banner = %+v, want Not confirmed", a.UI.Banner.Peek())
	}
	if !tt.HasText(content.BannerNotConfirmedTitle) || !tt.HasText(content.BannerNotConfirmedBody) {
		t.Errorf("not-confirmed banner not shown; texts=%q", tt.Texts())
	}
	noUntracked(t, tt)
}

func TestDarkThemeHomeRenders(t *testing.T) {
	a, _ := newUIApp(t, nil, app.Options{NoToasts: true})
	tt := mountDemo(t, a)
	tt.SetDark(true)
	tt.Frame()
	if !tt.HasText("Noise cancelling · Ultra") || a.UI.Page.Peek() != app.PageHome {
		t.Fatal("dark theme broke Home content")
	}
	noUntracked(t, tt)
}

func TestKeyboardActivationOfControls(t *testing.T) {
	a, _ := newUIApp(t, nil, app.Options{NoToasts: true})
	tt := mountDemo(t, a)

	// Option tile: focus the Off noise tile and press Enter.
	if err := tt.Focus("Off"); err != nil {
		t.Fatalf("focus Off tile: %v", err)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if a.UI.State.Peek().Noise.Mode != profile.NoiseOff {
		t.Fatalf("Enter on focused Off tile did not change mode: %+v", a.UI.State.Peek().Noise)
	}

	// Toggles and tabs keep their dedicated keyboard tests in the components
	// package; here the Settings switch state was already verified by click.
	noUntracked(t, tt)
}

func TestAllScreensRenderInDarkMode(t *testing.T) {
	a, _ := newUIApp(t, nil, app.Options{NoToasts: true})
	tt := mountDemo(t, a)
	tt.SetDark(true)
	tt.Frame()
	for _, page := range []app.Page{app.PageFind, app.PageShortcuts, app.PageSettings, app.PageHome} {
		a.SetPage(page)
		tt.Frame()
		if a.UI.Page.Peek() != page {
			t.Fatalf("page = %v, want %v", a.UI.Page.Peek(), page)
		}
		noUntracked(t, tt)
	}
}

// TestAlreadyConnectedEarbudsOpenHomeOnLaunch covers the launch path on a PC
// where Windows already reports the X8i as connected: no Connect press is
// needed, the app reads the earbuds and lands on Home.
func TestAlreadyConnectedEarbudsOpenHomeOnLaunch(t *testing.T) {
	live := &stubbornTransport{base: demo.New(demo.Options{})}
	rt := transport.Runtime{
		Discover: func(context.Context) ([]transport.Device, error) {
			return []transport.Device{{
				ID: "12:34:56:78:9A:BC", Name: "HONOR CHOICE Earbuds X8i", Address: "12:34:56:78:9A:BC",
				Paired: true, Connected: true, Recommended: true,
			}}, nil
		},
		Transport:  live,
		Demo:       demo.New(demo.Options{}),
		DemoDevice: demo.Device(),
	}
	a := app.New(rt, app.Options{Inline: true, NoToasts: true, PollInterval: -1})
	tt := ui.NewTesterWith(View(a), 1240, 840, ui.TesterOptions{Now: uiTestNow})
	t.Cleanup(tt.Close)
	tt.SetTitleBar(uiTitleBar)
	tt.Advance(20 * time.Millisecond) // fires Boot; nothing is clicked
	tt.Frame()

	if a.UI.Page.Peek() != app.PageHome || a.UI.Phase.Peek() != app.PhaseConnected || a.UI.Mode.Peek() != app.ModeLive {
		t.Fatalf("launch with connected earbuds: page=%v phase=%v mode=%v banner=%+v",
			a.UI.Page.Peek(), a.UI.Phase.Peek(), a.UI.Mode.Peek(), a.UI.Banner.Peek())
	}
	for _, want := range []string{content.HomeTitle, content.HomeNoiseTitle, content.StatusConnected, "50%", "Noise cancelling · Ultra"} {
		if !tt.HasText(want) {
			t.Errorf("home missing %q after auto-connect; texts=%q", want, tt.Texts())
		}
	}
	if tt.HasText(content.ConnectTitle) {
		t.Error("connect screen still showing after auto-connect")
	}
	noUntracked(t, tt)
}

// TestDisconnectedX8iKeepsLaunchOnConnectScreen is the opposite launch case:
// nothing opens until the user asks, and the Connect button still works.
func TestDisconnectedX8iKeepsLaunchOnConnectScreen(t *testing.T) {
	live := &stubbornTransport{base: demo.New(demo.Options{})}
	rt := transport.Runtime{
		Discover: func(context.Context) ([]transport.Device, error) {
			return []transport.Device{{
				ID: "12:34:56:78:9A:BC", Name: "HONOR CHOICE Earbuds X8i", Address: "12:34:56:78:9A:BC",
				Paired: true, Recommended: true,
			}}, nil
		},
		Transport:  live,
		Demo:       demo.New(demo.Options{}),
		DemoDevice: demo.Device(),
	}
	a := app.New(rt, app.Options{Inline: true, NoToasts: true, PollInterval: -1})
	tt := ui.NewTesterWith(View(a), 1240, 840, ui.TesterOptions{Now: uiTestNow})
	t.Cleanup(tt.Close)
	tt.SetTitleBar(uiTitleBar)
	tt.Advance(20 * time.Millisecond)
	tt.Frame()

	if a.UI.Page.Peek() != app.PageConnect || a.UI.Phase.Peek() != app.PhaseIdle {
		t.Fatalf("launch with disconnected earbuds: page=%v phase=%v", a.UI.Page.Peek(), a.UI.Phase.Peek())
	}
	if !tt.HasText(content.ConnectTitle) {
		t.Fatal("connect screen missing")
	}
	if err := tt.Click("Connect to HONOR CHOICE Earbuds X8i"); err != nil {
		t.Fatalf("click Connect: %v", err)
	}
	tt.Frame()
	if a.UI.Page.Peek() != app.PageHome || a.UI.Phase.Peek() != app.PhaseConnected {
		t.Fatalf("manual connect: page=%v phase=%v banner=%+v", a.UI.Page.Peek(), a.UI.Phase.Peek(), a.UI.Banner.Peek())
	}
	noUntracked(t, tt)
}
