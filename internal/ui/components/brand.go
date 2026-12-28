package components

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"budsdeck/internal/content"
	"budsdeck/internal/ui/art"
	"budsdeck/internal/ui/theme"
)

// BrandLockup is the sidebar brand: the original earbud mark plus the name.
func BrandLockup() ui.Element {
	return ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
		ui.Image(art.Logo).Style(s.Width(34), s.Height(34))
		ui.Column().Style(s.Gap(0)).Children(func() {
			ui.Text(content.AppName).Style(
				s.Font(theme.FontFamily),
				s.FontSize(17),
				s.FontWeight(theme.WeightTitle),
				s.LetterSpacing(-0.3),
				s.LineHeight(1.15),
				s.TextColor(theme.Ink),
			)
			ui.Text(content.Tagline).Style(
				s.Font(theme.FontFamily),
				s.FontSize(11.5),
				s.FontWeight(theme.WeightInput),
				s.TextColor(theme.InkMuted),
			)
		})
	})
}

// Dot is a tiny neutral separator used between metadata items.
func Dot() ui.Element {
	return ui.Box().Style(s.Width(3), s.Height(3), s.Radius(999), s.Background(theme.InkFaint), s.NoShrink(true))
}
