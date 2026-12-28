package theme

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/style"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestProbeRender(t *testing.T) {
	if os.Getenv("BUDSDECK_PROBE") == "" {
		t.Skip("set BUDSDECK_PROBE=1 to render the probe")
	}
	view := func() {
		c := ui.Current()
		Install(c)
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(10), s.Background(Canvas)).Children(func() {
			ui.Text("Inter Variable 400 — Your earbuds, in your control.").Style(s.Font(FontFamily), s.FontSize(22), s.FontWeight(WeightBody), s.TextColor(Ink))
			ui.Text("Display 32/660 — HONOR CHOICE Earbuds X8i").Style(Display(32))
			ui.Text("Heading 20/660 — Noise control").Style(Heading(20))
			ui.Text("Title 16/650 — Spatial surround sound").Style(Title(16))
			ui.Row().Style(s.Gap(16)).Children(func() {
				ui.Text("560 Play / Pause").Style(Label(14))
				ui.Text("600 ACTIVE").Style(s.FontWeight(WeightActive), s.FontSize(14), s.TextColor(Accent))
				ui.Text("620 Strong copy").Style(Strong(14))
				ui.Text("650 MICRO LABEL").Style(Micro(11), s.TextColor(Accent))
				ui.Text("680 PILL").Style(s.FontWeight(WeightPill), s.FontSize(12), s.TextColor(Success))
				ui.Text("50% 60% 80%").Style(Numeric(30, WeightLabel))
			})
			ui.Row().Style(s.Gap(12)).Children(func() {
				ui.Box().Style(s.Width(120), s.Height(56), s.Radius(14), s.Background(Accent), s.Shadow(s.BoxShadow{Y: 8, Blur: 20, Color: ShadowTint})).Children(func() {
					ui.Text("Accent").Style(s.FontWeight(WeightButton), s.TextColor(OnAccent), s.Padding(14))
				})
				ui.Box().Style(s.Width(120), s.Height(56), s.Radius(14), ui.GradientFill(ui.LinearGradient{Angle: 135, Stops: []ui.GradientStop{{Color: s.Hex("#DCE8FF"), At: 0}, {Color: s.Hex("#FFFFFF"), At: 1}}})).Children(func() {
					ui.Text("Gradient").Style(s.FontWeight(WeightButton), s.TextColor(Ink), s.Padding(14))
				})
				ui.Box().Style(s.Width(120), s.Height(56), s.Radius(14), s.Background(Card), s.BorderWidth(1), s.BorderColor(Line), s.Shadow(s.BoxShadow{Y: 4, Blur: 16, Color: ShadowTint})).Children(func() {
					ui.Text("Card").Style(s.FontWeight(WeightButton), s.TextColor(Ink), s.Padding(14))
				})
			})
		})
	}
	img := ui.Render(view, 900, 330, 1)
	out := filepath.Join(os.TempDir(), "budsdeck_font_probe.png")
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

var _ = style.Hex
