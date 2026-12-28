package icons

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestIconsParseWithoutUnsupportedFeatures(t *testing.T) {
	if len(parsed) < 30 {
		t.Fatalf("parsed %d icons, want at least 30", len(parsed))
	}
	for name, svg := range parsed {
		if missing := svg.Unsupported(); len(missing) > 0 {
			t.Errorf("%s uses unsupported SVG features: %v", name, missing)
		}
		if w, h := svg.Size(); w != 24 || h != 24 {
			t.Errorf("%s size = %vx%v, want 24x24", name, w, h)
		}
	}
}

func TestIconContactSheet(t *testing.T) {
	if os.Getenv("BUDSDECK_PROBE") == "" {
		t.Skip("set BUDSDECK_PROBE=1 to render the contact sheet")
	}
	names := Names()
	view := func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Background(s.Hex("#FFFFFF"))).Children(func() {
			for i := 0; i < len(names); i += 6 {
				ui.Row().Style(s.Gap(18), s.Align(s.Center)).Children(func() {
					for _, name := range names[i:min(i+6, len(names))] {
						ui.Column().Style(s.Width(108), s.Height(74), s.Align(s.Center), s.Gap(4)).Children(func() {
							ui.Icon(ByName(name)).Style(s.Width(30), s.Height(30), s.TextColor(s.Hex("#12203A")))
							ui.Text(name).Style(s.FontSize(10), s.TextColor(s.Hex("#6B768B")))
						})
					}
				})
			}
		})
	}
	img := ui.Render(view, 780, 20+((len(names)+5)/6)*74+8, 1)
	out := filepath.Join(os.TempDir(), "budsdeck_icons_sheet.png")
	f, err := os.Create(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	t.Logf("wrote %s", out)
}
