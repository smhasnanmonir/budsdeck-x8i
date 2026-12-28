package shell

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"budsdeck/internal/app"
	"budsdeck/internal/content"
	"budsdeck/internal/ui/components"
	"budsdeck/internal/ui/icons"
	"budsdeck/internal/ui/theme"
)

// Topbar is the draggable header above every main screen: title, subtitle,
// plain status text and the refresh button.
func Topbar(a *app.App, bar ui.Reader[ui.TitleBar], title, subtitle string) ui.Element {
	return ui.Row().
		DragWindow().
		Style(
			s.Width(s.Fill),
			s.Align(s.Center),
			s.Gap(16),
			s.Padding(func() s.Edges {
				b := bar.Get()
				return s.Pad(b.Bottom+12, 34, 12, 34)
			}),
		).
		Children(func() {
			ui.Column().Style(s.Grow(1), s.Gap(2), s.MinWidth(0)).Children(func() {
				ui.Text(title).Style(theme.Heading(22))
				ui.Text(subtitle).Style(
					s.Font(theme.FontFamily), s.FontSize(13), s.FontWeight(theme.WeightBody),
					s.LineHeight(1.4), s.TextColor(theme.InkMuted),
				)
			})
			ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
				ui.Dynamic(func() {
					tone, label, busy := statusFor(a.UI.Mode.Get(), a.UI.Phase.Get())
					components.StatusInline(tone, label, busy)
				})
				topbarSync(a)
			})
		})
}

func topbarSync(a *app.App) ui.Element {
	busy := func() bool { return a.UI.Pending.Get()[app.KeySync] }
	el := ui.ButtonBase().
		Label(content.SyncTooltip).
		Tooltip(content.SyncTooltip).
		Disabled(func() bool {
			return a.UI.Phase.Get() != app.PhaseConnected || busy()
		}).
		OnClick(a.Sync).
		FocusRingOffset(2)
	el.BaseStyle(
		s.Width(32), s.Height(32), s.Radius(7),
		s.Align(s.Center), s.Justify(s.Center),
		s.Background(s.Transparent),
		s.Hover(s.Background(theme.CardSoftHover)),
		s.Pressed(s.Background(theme.CardSoft)),
		s.Cursor(s.CursorPointer),
		s.Disabled(s.Cursor(s.CursorDefault)),
	)
	el.Children(func() {
		ui.Dynamic(func() {
			if busy() {
				ui.Spinner().Style(s.Width(16), s.Height(16), s.TextColor(theme.Accent))
				return
			}
			ui.Icon(icons.Refresh).Style(s.Width(17), s.Height(17), s.TextColor(theme.InkSoft))
		})
	})
	return el
}
