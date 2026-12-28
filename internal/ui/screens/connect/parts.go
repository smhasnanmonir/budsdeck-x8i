package connect

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"budsdeck/internal/app"
	"budsdeck/internal/content"
	"budsdeck/internal/profile"
	"budsdeck/internal/transport"
	"budsdeck/internal/ui/components"
	"budsdeck/internal/ui/icons"
	"budsdeck/internal/ui/theme"
)

// transportDevice is a type alias so ui.For's callback stays readable.
type transportDevice = transport.Device

func deviceRow(a *app.App) func(d transportDevice) {
	return func(d transportDevice) {
		ui.Row().
			Style(
				s.Width(s.Fill), s.Padding(10, 12), s.Gap(10), s.Align(s.Center),
				s.Radius(10), s.Background(theme.CardSoft), s.BorderWidth(1), s.BorderColor(theme.LineSoft),
			).
			Children(func() {
				fg := theme.InkMuted
				if d.Recommended {
					fg = theme.Accent
				}
				ui.Icon(icons.Earbud).Style(s.Width(18), s.Height(18), s.TextColor(fg), s.NoShrink(true))
				ui.Column().Style(s.Grow(1), s.Gap(3), s.MinWidth(0)).Children(func() {
					ui.Text(d.Label()).Style(
						s.Font(theme.FontFamily), s.FontSize(14), s.FontWeight(theme.WeightStrong),
						s.TextColor(theme.Ink), s.SingleLine(true),
					)
					// State and metadata read as one quiet line of text with
					// small separators instead of a row of coloured badges.
					ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Align(s.Center), s.Wrap(true)).Children(func() {
						if d.Recommended {
							ui.Text(content.ConnectRecommended).Style(
								s.Font(theme.FontFamily), s.FontSize(11.5), s.FontWeight(theme.WeightActive), s.TextColor(theme.Accent),
							)
						} else {
							ui.Text(content.ConnectTryBadge).Style(
								s.Font(theme.FontFamily), s.FontSize(11.5), s.FontWeight(theme.WeightActive), s.TextColor(theme.InkSoft),
							)
						}
						components.Dot()
						if d.Connected {
							components.StatusDot(components.ToneSuccess)
							ui.Text(content.ConnectConnectedBadge).Style(
								s.Font(theme.FontFamily), s.FontSize(11.5), s.FontWeight(theme.WeightActive), s.TextColor(theme.Success),
							)
							components.Dot()
						}
						meta := profile.AddressLabel(d.Address)
						if meta != "" {
							meta += " · "
						}
						meta += content.ConnectRowPairedMeta
						ui.Text(meta).Style(
							s.Font(theme.FontFamily), s.FontSize(11.5), s.FontWeight(theme.WeightInput),
							s.TextColor(theme.InkMuted), s.FontFeatures("tnum"), s.SingleLine(true),
						)
					})
				})
				ui.DynamicOn(
					func() bool { return a.UI.ConnectingID.Get() == d.ID },
					func(mine bool) {
						if mine {
							ui.Row().
								Style(s.Padding(7, 12), s.MinHeight(36), s.Gap(7), s.Align(s.Center), s.Radius(8), s.Background(theme.Card), s.BorderWidth(1), s.BorderColor(theme.Line)).
								Children(func() {
									ui.Spinner().Style(s.Width(14), s.Height(14), s.TextColor(theme.Accent))
									ui.Text(content.ConnectConnecting).Style(s.Font(theme.FontFamily), s.FontSize(12.5), s.FontWeight(theme.WeightButton), s.TextColor(theme.InkSoft), s.NoWrap(true))
								})
							return
						}
						var btn ui.Element
						if d.Recommended {
							btn = components.PrimaryAction(content.ConnectButtonLabel, nil, func() { a.Connect(d) })
						} else {
							btn = components.SecondaryAction(content.ConnectButtonLabel, nil, func() { a.Connect(d) })
						}
						btn.Label(content.ConnectToLabel(d.Label()))
						btn.Disabled(func() bool { return a.UI.ConnectingID.Get() != "" })
					},
				)
			})
	}
}

func demoCard(a *app.App) ui.Element {
	return ui.Column().
		Style(
			s.Width(s.Fill), s.Padding(18, 18), s.Gap(8), s.Radius(14),
			s.Background(theme.Card), s.BorderWidth(1), s.BorderColor(theme.Line),
		).
		Children(func() {
			ui.Text(content.ConnectDemoTitle).Style(theme.Title(16))
			ui.Text(content.ConnectDemoBody).Style(theme.Body(13))
			ui.Box().Style(s.Padding(6, 0, 0, 0)).Children(func() {
				btn := components.SecondaryAction(content.ConnectDemoButton, nil, a.ConnectDemo)
				btn.Style(s.AlignSelf(s.Start))
				btn.Disabled(func() bool { return a.UI.Phase.Get() == app.PhaseConnecting })
			})
		})
}
