// Package flow wires the app model to the window: theme, shortcuts, boot and
// the connect-versus-shell split.
package flow

import (
	"github.com/egoist/mygo/ui"

	"budsdeck/internal/app"
	"budsdeck/internal/ui/screens/connect"
	"budsdeck/internal/ui/shell"
	"budsdeck/internal/ui/theme"
)

// Root returns the window content.
func Root(a *app.App) *ui.Content { return ui.View(View(a)) }

// View returns the root view function; tests mount it with ui.NewTester.
func View(a *app.App) func() { return func() { rootView(a) } }

func rootView(a *app.App) {
	c := ui.Current()
	theme.Install(c)
	c.Root().Style(
		sBackgroundCanvas,
		sFontFamily,
		sFontSize15,
		sTextInk,
	)
	a.Attach(c)

	// Global navigation and sync shortcuts (Cmd = Ctrl on Windows/Linux).
	ui.Shortcut(ui.Cmd, ui.Key1, func() { a.SetPage(app.PageHome) })
	ui.Shortcut(ui.Cmd, ui.Key2, func() { a.SetPage(app.PageFind) })
	ui.Shortcut(ui.Cmd, ui.Key3, func() { a.SetPage(app.PageShortcuts) })
	ui.Shortcut(ui.Cmd, ui.Key4, func() { a.SetPage(app.PageSettings) })
	ui.Shortcut(ui.Cmd, ui.KeyR, func() { a.Sync() })

	ui.DynamicOn(a.UI.Page.Get, func(p app.Page) {
		if p == app.PageConnect {
			connect.Screen(a)
			return
		}
		shell.Screen(a, p)
	})
	// Boot after the first frame so it runs as a handler, never inside mount.
	c.After(0, a.Boot)
}
