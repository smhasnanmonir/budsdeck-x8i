package art

import (
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestArtAssetsParseWithoutUnsupportedFeatures(t *testing.T) {
	if len(parsed) == 0 {
		t.Fatal("no art assets parsed")
	}
	for name, svg := range parsed {
		if missing := svg.Unsupported(); len(missing) > 0 {
			t.Errorf("%s uses unsupported SVG features: %v", name, missing)
		}
	}
}

func TestArtProbe(t *testing.T) {
	if os.Getenv("BUDSDECK_PROBE") == "" {
		t.Skip("set BUDSDECK_PROBE=1 to render the art probe")
	}
	names := []string{"logo-mark", "bud-left", "bud-right", "hero-buds", "shortcut-bud", "app-icon"}
	view := func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16), s.Background(s.Hex("#EAF0F8"))).Children(func() {
			ui.Row().Style(s.Gap(16), s.Align(s.Center)).Children(func() {
				ui.Box().Style(s.Width(360), s.Height(300), s.Radius(20), s.Background(s.Hex("#FFFFFF"))).Children(func() {
					ui.Image(BudLeft).Style(s.Width(220), s.Height(275), s.Margin(45, 70, 0, 0))
				})
				ui.Box().Style(s.Width(360), s.Height(300), s.Radius(20), s.Background(s.Hex("#FFFFFF"))).Children(func() {
					ui.Image(BudRight).Style(s.Width(220), s.Height(275), s.Margin(45, 70, 0, 0))
				})
			})
			ui.Row().Style(s.Gap(16), s.Align(s.Center)).Children(func() {
				ui.Box().Style(s.Width(560), s.Height(360), s.Radius(20), s.Background(s.Hex("#FFFFFF"))).Children(func() {
					ui.Image(HeroBuds).Style(s.Width(520), s.Height(362))
				})
				ui.Box().Style(s.Width(240), s.Height(360), s.Radius(20), s.Background(s.Hex("#FFFFFF"))).Children(func() {
					ui.Image(ShortcutBud).Style(s.Width(220), s.Height(280), s.Margin(30, 10, 0, 10))
				})
			})
			ui.Row().Style(s.Gap(16), s.Align(s.Center)).Children(func() {
				ui.Box().Style(s.Width(64), s.Height(64)).Children(func() { ui.Image(Logo).Style(s.Width(64), s.Height(64)) })
				ui.Box().Style(s.Width(120), s.Height(120), s.Radius(26), s.Overflow(s.Clip)).Children(func() { ui.Image(AppIcon).Style(s.Width(120), s.Height(120)) })
			})
		})
	}
	img := ui.Render(view, 900, 880, 1)
	out := filepath.Join(os.TempDir(), "budsdeck_art_probe.png")
	f, err := os.Create(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	t.Logf("wrote %s (assets: %v)", out, names)
}

func TestWriteAppIcon(t *testing.T) {
	if os.Getenv("BUDSDECK_WRITE_ICON") == "" {
		t.Skip("set BUDSDECK_WRITE_ICON=1 to write resources/icon.png")
	}
	img := AppIcon.Image(1024, 1024, color.White)
	if img == nil {
		t.Fatal("SVG.Image returned nil")
	}
	out := filepath.Join("..", "..", "..", "resources", "icon.png")
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	t.Logf("wrote %s (%dx%d)", out, img.Bounds().Dx(), img.Bounds().Dy())
}
