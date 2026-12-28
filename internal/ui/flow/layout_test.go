package flow

import (
	"context"
	"testing"

	"github.com/egoist/mygo/ui"

	"budsdeck/internal/app"
	"budsdeck/internal/content"
	"budsdeck/internal/transport"
)

// Layout regression tests. They measure the elements the tester lays out in
// the default 1240x840 window so clipping, overflow and layout jumps come back
// as test failures rather than as visual regressions.

const (
	layoutW = 1240
	layoutH = 840
	// contentRight is the right edge of the scrolling content column at the
	// default window size (window width minus the 34 px page padding).
	contentRight = layoutW - 34
)

func layoutRect(t *testing.T, tt *ui.Tester, label string) ui.Rect {
	t.Helper()
	r, ok := tt.Find(label)
	if !ok {
		t.Fatalf("element %q not found", label)
	}
	return r
}

func TestSettingsCardsFitInsideTheWindow(t *testing.T) {
	a, _ := newUIApp(t, nil, app.Options{NoToasts: true})
	tt := mountDemo(t, a)
	if err := tt.Click("Settings"); err != nil {
		t.Fatalf("click Settings: %v", err)
	}
	tt.Frame()

	// The two device-card actions stay inside the card and never overlap:
	// Change device used to run past the card's right edge.
	change := layoutRect(t, tt, content.SettingsSwitchDevice)
	if change.X+change.W > contentRight+0.5 {
		t.Errorf("Change device right edge = %.1f, overflows the card edge %d", change.X+change.W, contentRight)
	}
	sync := layoutRect(t, tt, content.SettingsSyncNow)
	if sync.X+sync.W > change.X {
		t.Errorf("Sync now (%.1f..%.1f) overlaps Change device (from %.1f)", sync.X, sync.X+sync.W, change.X)
	}

	// The whole Settings page fits the default window, so the last card and
	// both buttons end above the bottom edge without scrolling.
	for _, label := range []string{content.SettingsDualTitle, content.SettingsSyncNow, content.SettingsSwitchDevice} {
		r := layoutRect(t, tt, label)
		if r.Y+r.H > layoutH {
			t.Errorf("%q bottom = %.1f, want within window height %d", label, r.Y+r.H, layoutH)
		}
	}
	noUntracked(t, tt)
}

func TestShortcutsColumnsFitAndDoNotShift(t *testing.T) {
	a, _ := newUIApp(t, nil, app.Options{NoToasts: true})
	tt := mountDemo(t, a)
	if err := tt.Click("Shortcuts"); err != nil {
		t.Fatalf("click Shortcuts: %v", err)
	}
	tt.Frame()

	tabs := []struct {
		tab      string
		tip      string
		answer   string
		caption  string
		otherTip string
	}{
		{content.ShortcutsTabTap, content.ShortcutsTapTip3, content.ShortcutsTapCallWhat, content.ShortcutsTapArtCaption, content.ShortcutsHoldTip3},
		{content.ShortcutsTabHold, content.ShortcutsHoldTip3, content.ShortcutsHoldCallWhat, content.ShortcutsHoldArtCaption, content.ShortcutsTapTip3},
	}
	var badgeTap ui.Rect
	for i, tc := range tabs {
		if err := tt.Click(tc.tab); err != nil {
			t.Fatalf("click tab %q: %v", tc.tab, err)
		}
		tt.Frame()
		if tt.HasText(tc.otherTip) {
			t.Errorf("%s: shows the other tab's tip %q", tc.tab, tc.otherTip)
		}
		// Every part of both columns ends inside the window: the tips card
		// and the call card used to run past the bottom edge on the Hold tab.
		for _, label := range []string{
			"Good to know", tc.tip, tc.answer, tc.caption, content.ShortcutsFixedBadge,
		} {
			r, ok := tt.Find(label)
			if !ok {
				t.Fatalf("%s: %q not found", tc.tab, label)
			}
			if r.Y+r.H > layoutH {
				t.Errorf("%s: %q bottom = %.1f, outside the %d px window", tc.tab, label, r.Y+r.H, layoutH)
			}
		}
		// The illustration column keeps its height across tabs: a wrapping
		// caption or call header must not push the call card down.
		badge := layoutRect(t, tt, content.ShortcutsFixedBadge)
		if i == 0 {
			badgeTap = badge
		} else if badge != badgeTap {
			t.Errorf("call card badge moved between tabs: %+v vs %+v", badge, badgeTap)
		}
	}
	noUntracked(t, tt)
}

func TestFindActionAndPanelsStayPut(t *testing.T) {
	a, _ := newUIApp(t, nil, app.Options{NoToasts: true})
	tt := mountDemo(t, a)
	a.SetPage(app.PageFind)
	tt.Frame()

	heading := layoutRect(t, tt, content.FindLeftLabel)
	ring := layoutRect(t, tt, content.FindRingLeft)
	if !tt.HasText(content.FindIllustrationNote) {
		t.Error("idle caption missing")
	}

	if err := tt.Click(content.FindRingLeft); err != nil {
		t.Fatalf("ring left: %v", err)
	}
	tt.Frame()
	// Stop replaces Ring in the same fixed-size slot, so nothing moves.
	stop := layoutRect(t, tt, content.StopRingingLabel(content.FindLeftLabel))
	if stop != ring {
		t.Errorf("action button moved when ringing: ring %+v, stop %+v", ring, stop)
	}
	if got := layoutRect(t, tt, content.FindLeftLabel); got != heading {
		t.Errorf("left panel moved when ringing: %+v -> %+v", heading, got)
	}

	if err := tt.Click(content.FindRingRight); err != nil {
		t.Fatalf("ring right: %v", err)
	}
	tt.Frame()
	// The both-ringing notice replaces the caption in the same fixed slot;
	// the panels and the action buttons must not jump.
	if tt.HasText(content.FindIllustrationNote) || !tt.HasText(content.FindBothNote) {
		t.Error("both-ringing notice did not replace the idle caption")
	}
	both := layoutRect(t, tt, content.FindBothNote)
	if both.Y+both.H > layoutH {
		t.Errorf("both-ringing notice bottom = %.1f, outside the window", both.Y+both.H)
	}
	if got := layoutRect(t, tt, content.FindLeftLabel); got != heading {
		t.Errorf("left panel jumped when both ring: %+v -> %+v", heading, got)
	}
	if got := layoutRect(t, tt, content.StopRingingLabel(content.FindLeftLabel)); got != ring {
		t.Errorf("action button jumped when both ring: %+v -> %+v", ring, got)
	}
	noUntracked(t, tt)
}

func TestConnectRowWithoutAddressDoesNotRepeatMetadata(t *testing.T) {
	a := newBareConnectApp(t, []transport.Device{
		{ID: "AA:BB:CC:DD:EE:FF", Name: "Long Name Speaker", Paired: true},
	})
	tt := mount(t, a, false)
	if err := tt.Click("Show other paired devices (1)"); err != nil {
		t.Fatalf("show other devices: %v", err)
	}
	tt.Frame()
	if tt.HasText(content.ConnectRowPairedMeta + " · " + content.ConnectRowPairedMeta) {
		t.Error("row repeats 'Paired in Windows' when the device has no address")
	}
	if !tt.HasExactText(content.ConnectRowPairedMeta) {
		t.Errorf("row missing the single paired note; texts=%q", tt.Texts())
	}
	noUntracked(t, tt)
}

func newBareConnectApp(t *testing.T, devs []transport.Device) *app.App {
	t.Helper()
	rt := transport.Runtime{
		Discover: func(ctx context.Context) ([]transport.Device, error) {
			return devs, nil
		},
		Transport: &noopDialer{},
	}
	return app.New(rt, app.Options{Inline: true, NoToasts: true, PollInterval: -1})
}
