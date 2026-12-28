// Package components holds BudsDeck's reusable interface pieces. Screens
// compose these instead of restyling primitives; each component owns its
// defaults through BaseStyle so callers can still override them.
package components

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"budsdeck/internal/ui/theme"
)

// Card is the main panel used across the app: a flat surface with a hairline
// border, modest corners and no drop shadow.
func Card(children func()) ui.Element {
	return ui.Column().
		Style(
			s.Width(s.Fill),
			s.Padding(20, 22),
			s.Gap(14),
			s.Background(theme.Card),
			s.Radius(14),
			s.BorderWidth(1),
			s.BorderColor(theme.Line),
		).
		Children(children)
}

// SoftCard is a quieter inset panel without a shadow.
func SoftCard(children func()) ui.Element {
	return ui.Column().
		Style(
			s.Background(theme.CardSoft),
			s.Radius(10),
			s.Padding(12, 14),
			s.Gap(6),
			s.BorderWidth(1),
			s.BorderColor(theme.LineSoft),
		).
		Children(children)
}

// CardTitle is the heading at the top of a card.
func CardTitle(text string) ui.Element {
	return ui.Text(text).Style(theme.Title(16))
}

// SectionLabel groups content on the canvas.
func SectionLabel(text string) ui.Element {
	return ui.Text(text).Style(theme.Micro(10.5), s.Padding(0, 2))
}

// Divider draws a hairline inside a card.
func Divider() ui.Element {
	return ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(theme.LineSoft))
}

// SideBadge is the small L/R marker used beside earbud rows.
func SideBadge(letter string) ui.Element {
	return ui.Box().
		Style(s.Width(26), s.Height(26), s.Radius(7), s.Background(theme.CardSoft), s.BorderWidth(1), s.BorderColor(theme.Line), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true)).
		Children(func() {
			ui.Text(letter).Style(s.Font(theme.FontFamily), s.FontSize(11.5), s.FontWeight(theme.WeightTitle), s.TextColor(theme.InkSoft))
		})
}

// Spacer keeps column children apart inside scroll areas.
func Spacer(h float32) ui.Element {
	return ui.Box().Style(s.Width(s.Fill), s.Height(h), s.NoShrink(true))
}
