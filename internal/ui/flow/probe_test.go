package flow

import (
	"context"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"budsdeck/internal/app"
	"budsdeck/internal/transport"
	"budsdeck/internal/transport/demo"
)

// newProbeApp builds an inline app with three paired devices for screenshots.
func newProbeApp() *app.App {
	d := demo.New(demo.Options{})
	rt := transport.Runtime{
		Discover: func(ctx context.Context) ([]transport.Device, error) {
			return []transport.Device{
				{ID: "12:34:56:78:9A:BC", Name: "HONOR CHOICE Earbuds X8i", Address: "12:34:56:78:9A:BC", Paired: true, Connected: true, Recommended: true},
				{ID: "11:22:33:44:55:66", Name: "Work Headphones", Address: "11:22:33:44:55:66", Paired: true},
				{ID: "AA:BB:CC:DD:EE:FF", Name: "Living Room Speaker", Address: "AA:BB:CC:DD:EE:FF", Paired: true},
			}, nil
		},
		Transport:  &noopTransport{},
		Demo:       d,
		DemoDevice: demo.Device(),
	}
	// NoAutoConnect keeps the probe on the connect screen even though the
	// fixture device is marked connected (the noop transport cannot connect).
	return app.New(rt, app.Options{Inline: true, NoToasts: true, PollInterval: -1, NoAutoConnect: true})
}

type noopTransport struct{}

func (noopTransport) Dial(ctx context.Context, dev transport.Device) (transport.Link, error) {
	return nil, transport.ErrUnsupported
}

func mountProbe(t *testing.T, a *app.App) *ui.Tester {
	t.Helper()
	tt := ui.NewTesterWith(View(a), 1240, 840, ui.TesterOptions{Now: time.Date(2026, 12, 28, 14, 42, 0, 0, time.UTC)})
	t.Cleanup(tt.Close)
	tt.SetTitleBar(ui.TitleBar{Height: 32, Bottom: 32, Right: 138})
	tt.Advance(20 * time.Millisecond) // fire Boot timer
	return tt
}

func saveShot(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	dir := filepath.Join("..", "..", "..", "screenshots")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, tt.Image()); err != nil {
		t.Fatal(err)
	}
}

func TestProbeConnect(t *testing.T) {
	if os.Getenv("BUDSDECK_PROBE") == "" {
		t.Skip("set BUDSDECK_PROBE=1 to render screenshots")
	}
	a := newProbeApp()
	tt := mountProbe(t, a)
	saveShot(t, tt, "01-connect.png")
	t.Log("saved connect screenshot; untracked:", tt.Untracked(), "remakes:", len(tt.Remakes()))
}

func openDemo(t *testing.T, a *app.App) *ui.Tester {
	t.Helper()
	tt := mountProbe(t, a)
	if err := tt.Click("Open demo"); err != nil {
		t.Fatalf("click Open demo: %v", err)
	}
	tt.Frame()
	if a.UI.Phase.Peek() != app.PhaseConnected {
		t.Fatalf("demo not connected: phase=%v banner=%+v", a.UI.Phase.Peek(), a.UI.Banner.Peek())
	}
	// Park the pointer on the title bar so no card keeps a stray hover tint
	// from the click that opened the demo.
	tt.MoveTo(ui.Point{X: 1230, Y: 12})
	tt.Frame()
	return tt
}

func TestProbeHome(t *testing.T) {
	if os.Getenv("BUDSDECK_PROBE") == "" {
		t.Skip("set BUDSDECK_PROBE=1 to render screenshots")
	}
	a := newProbeApp()
	tt := openDemo(t, a)
	saveShot(t, tt, "02-home.png")
	tt.Scroll(ui.Point{X: 700, Y: 500}, 0, 320)
	tt.Frame()
	saveShot(t, tt, "03-home-scrolled.png")
	t.Log("untracked:", tt.Untracked())
}

func TestProbeScreens(t *testing.T) {
	if os.Getenv("BUDSDECK_PROBE") == "" {
		t.Skip("set BUDSDECK_PROBE=1 to render screenshots")
	}
	a := newProbeApp()
	tt := openDemo(t, a)

	a.SetPage(app.PageFind)
	tt.Frame()
	saveShot(t, tt, "04-find.png")
	if err := tt.Click("Ring Left earbud"); err != nil {
		t.Fatalf("ring left: %v", err)
	}
	tt.Advance(300 * time.Millisecond)
	saveShot(t, tt, "05-find-ringing.png")
	if err := tt.Click("Ring Right earbud"); err != nil {
		t.Fatalf("ring right: %v", err)
	}
	tt.Advance(120 * time.Millisecond)
	saveShot(t, tt, "06-find-both.png")

	a.SetPage(app.PageShortcuts)
	a.UI.ShortcutTab.Set(0)
	tt.Frame()
	saveShot(t, tt, "07-shortcuts-tap.png")
	a.UI.ShortcutTab.Set(1)
	tt.Frame()
	saveShot(t, tt, "08-shortcuts-hold.png")

	a.SetPage(app.PageSettings)
	tt.Frame()
	saveShot(t, tt, "09-settings.png")

	a.SetPage(app.PageHome)
	tt.Frame()
	tt.SetDark(true)
	tt.Frame()
	saveShot(t, tt, "10-home-dark.png")
	t.Log("untracked:", tt.Untracked())
}

func TestProbeConnectExpandedAndDark(t *testing.T) {
	if os.Getenv("BUDSDECK_PROBE") == "" {
		t.Skip("set BUDSDECK_PROBE=1 to render screenshots")
	}
	a := newProbeApp()
	tt := mountProbe(t, a)
	if err := tt.Click("Show other paired devices (2)"); err != nil {
		t.Fatalf("expand others: %v", err)
	}
	tt.Frame()
	saveShot(t, tt, "01b-connect-all-devices.png")
	tt.SetDark(true)
	tt.Frame()
	saveShot(t, tt, "01c-connect-dark.png")
}
