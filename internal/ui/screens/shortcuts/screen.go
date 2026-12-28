// Package shortcuts is the Shortcuts screen: editable tap actions on one tab
// and press-and-hold behavior with its noise-control cycle on the other.
package shortcuts

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"budsdeck/internal/app"
	"budsdeck/internal/content"
	"budsdeck/internal/ui/components"
	"budsdeck/internal/ui/theme"
)

// sideWidth is the width of the right-hand illustration column; Settings uses
// the same width so the column edge lines up across screens.
const sideWidth = 318

// Screen renders the Shortcuts page.
func Screen(a *app.App) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(18)).Children(func() {
		components.UnderlineTabs(a.UI.ShortcutTab, []string{content.ShortcutsTabTap, content.ShortcutsTabHold})
		ui.DynamicOn(a.UI.ShortcutTab.Get, func(tab int) {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Start), s.Gap(20)).Children(func() {
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(16)).Children(func() {
					if tab == 1 {
						holdTab(a)
					} else {
						tapTab(a)
					}
					// Tips sit under the gesture lists in the wide column so the
					// right column fits the window without being cut off.
					tipCard(tab)
				})
				ui.Column().Style(s.Width(sideWidth), s.NoShrink(true), s.Gap(16)).Children(func() {
					artCard(a, tab)
					callCard(tab)
				})
			})
		})
	})
}

func groupHeading(text string) ui.Element {
	return ui.Text(text).Style(
		s.Font(theme.FontFamily), s.FontSize(14), s.FontWeight(theme.WeightStrong),
		s.LetterSpacing(-0.1), s.TextColor(theme.InkSoft),
	)
}

// listCard is the rounded white container holding editable rows.
func listCard(children func()) ui.Element {
	return ui.Column().
		Style(
			s.Width(s.Fill),
			s.Padding(6),
			s.Gap(0),
			s.Background(theme.Card),
			s.Radius(12),
			s.BorderWidth(1),
			s.BorderColor(theme.Line),
		).
		Children(children)
}

func rowDivider() ui.Element {
	return ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(theme.LineSoft), s.Margin(0, 10))
}
