// Package shell is the frame around the four main screens: sidebar, top bar,
// inline banner and the scrolling page slot.
package shell

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"budsdeck/internal/app"
	"budsdeck/internal/content"
	"budsdeck/internal/ui/banners"
	"budsdeck/internal/ui/screens/find"
	"budsdeck/internal/ui/screens/home"
	"budsdeck/internal/ui/screens/settings"
	"budsdeck/internal/ui/screens/shortcuts"
	"budsdeck/internal/ui/theme"
)

func pageCopy(page app.Page) (title, subtitle string) {
	switch page {
	case app.PageFind:
		return content.FindTitle, content.FindSubtitle
	case app.PageShortcuts:
		return content.ShortcutsTitle, content.ShortcutsSubtitle
	case app.PageSettings:
		return content.SettingsTitle, content.SettingsSubtitle
	default:
		return content.HomeTitle, content.HomeSubtitle
	}
}

// Screen renders the sidebar and the current page. The root rebuilds it when
// the page changes, while pages with internal state (Shortcuts tabs) keep it
// across tab switches.
func Screen(a *app.App, page app.Page) {
	c := ui.Current()
	bar := c.TitleBar()
	ui.Row().
		Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(theme.Canvas), s.Align(s.Stretch)).
		Children(func() {
			Sidebar(a, bar)
			ui.Column().Style(s.Grow(1), s.Height(s.Fill), s.MinWidth(0)).Children(func() {
				title, subtitle := pageCopy(page)
				Topbar(a, bar, title, subtitle)
				ui.ScrollView().
					Style(s.Grow(1), s.Width(s.Fill)).
					Children(func() {
						ui.Column().
							Style(
								s.Width(s.Fill),
								s.MaxWidth(1080),
								s.AlignSelf(s.Center),
								s.Padding(16, 34, 30, 34),
								s.Gap(14),
							).
							Children(func() {
								banners.Slot(a)
								switch page {
								case app.PageFind:
									find.Screen(a)
								case app.PageShortcuts:
									shortcuts.Screen(a)
								case app.PageSettings:
									settings.Screen(a)
								default:
									home.Screen(a)
								}
							})
					})
			})
		})
}
