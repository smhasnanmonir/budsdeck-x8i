package components

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"budsdeck/internal/ui/theme"
)

// InfoNote is a quiet inline note used for explanations and tips: a plain
// icon beside the text, on the same soft surface as other inset panels.
func InfoNote(icon *ui.SVG, title, body string, tone Tone) ui.Element {
	fg, _, _ := ToneColors(tone)
	bg, border := theme.CardSoft, theme.LineSoft
	if tone == ToneWarning {
		bg, border = theme.WarningSoft, theme.Warning
	}
	if tone == ToneNeutral {
		fg = theme.InkMuted
	}
	return ui.Row().
		Style(
			s.Width(s.Fill),
			s.Padding(12, 14),
			s.Gap(10),
			s.Align(s.Start),
			s.Radius(10),
			s.Background(bg),
			s.BorderWidth(1),
			s.BorderColor(border),
		).
		Children(func() {
			ui.Icon(icon).Style(s.Width(16), s.Height(16), s.TextColor(fg), s.Margin(1, 0, 0, 0), s.NoShrink(true))
			ui.Column().Style(s.Grow(1), s.Gap(2), s.MinWidth(0)).Children(func() {
				ui.Text(title).Style(
					s.Font(theme.FontFamily),
					s.FontSize(13),
					s.FontWeight(theme.WeightStrong),
					s.TextColor(theme.Ink),
				)
				ui.Text(body).Style(
					s.Font(theme.FontFamily),
					s.FontSize(12.5),
					s.FontWeight(theme.WeightBody),
					s.LineHeight(1.45),
					s.TextColor(theme.InkSoft),
				)
			})
		})
}
