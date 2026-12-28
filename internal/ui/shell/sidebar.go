package shell

import (
	"github.com/egoist/mygo/style"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"budsdeck/internal/app"
	"budsdeck/internal/content"
	"budsdeck/internal/ui/components"
	"budsdeck/internal/ui/icons"
	"budsdeck/internal/ui/theme"
)

const sidebarWidth = 252

func navIcon(id string) *ui.SVG {
	switch id {
	case "home":
		return icons.Home
	case "find":
		return icons.Find
	case "shortcuts":
		return icons.Shortcuts
	default:
		return icons.Settings
	}
}

// Sidebar is the left navigation rail with the brand, four screens, a live
// device card and the version footer.
func Sidebar(a *app.App, bar ui.Reader[ui.TitleBar]) ui.Element {
	sel := ui.NewSelector(a.UI.Page)
	return ui.Column().
		Style(
			s.Width(sidebarWidth),
			s.Height(s.Fill),
			s.NoShrink(true),
			s.Background(theme.Sidebar),
			s.BorderWidth(0, 1, 0, 0),
			s.BorderColor(theme.Line),
			s.Padding(func() s.Edges {
				return s.Pad(bar.Get().Bottom+14, 16, 16, 16)
			}),
			s.Gap(0),
		).
		Children(func() {
			ui.Box().Style(s.Padding(6, 8, 18, 8)).DragWindow().Children(func() {
				components.BrandLockup()
			})
			ui.Column().Style(s.Gap(2)).Children(func() {
				for i, item := range content.Nav {
					navItem(a, sel, item, app.PageForNav(i))
				}
			})
			ui.Spacer()
			// Padding order is top, right, bottom, left: keep the card flush
			// with the sidebar rail on both sides and leave room underneath.
			ui.Box().Style(s.Padding(0, 0, 12, 0)).Children(func() {
				deviceCard(a)
			})
			// Hairline + spaced status bar: separates the footer from the
			// device card so it no longer reads as a line crammed under it.
			ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(theme.Line))
			ui.Row().Style(s.Padding(10, 0, 0, 0), s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Text(content.AppName+" "+content.Version).Style(
					s.Font(theme.FontFamily), s.FontSize(11), s.FontWeight(theme.WeightInput), s.TextColor(theme.InkMuted),
				)
				ui.Spacer()
				ui.Text(content.ProfileBadge).Style(
					s.Font(theme.FontFamily), s.FontSize(11), s.FontWeight(theme.WeightInput), s.TextColor(theme.InkMuted),
				)
			})
		})
}

func navItem(a *app.App, sel *ui.Selector[app.Page], item content.NavItem, page app.Page) ui.Element {
	isActive := func() bool { return sel.Is(page) }
	el := ui.ButtonBase().
		Label(item.Label).
		Tooltip(item.Caption + "  ·  Ctrl+" + item.Shortcut).
		OnClick(func() { a.SetPage(page) }).
		FocusRingOffset(1)
	el.BaseStyle(
		s.Width(s.Fill),
		s.Height(40),
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Gap(10),
		s.Padding(0, 10),
		s.Radius(8),
		s.Background(s.Transparent),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(theme.CardSoftHover)),
		s.Pressed(s.Background(theme.CardSoft)),
	)
	el.Style(s.When(isActive, s.Of(
		s.Background(theme.AccentSoft),
		s.Hover(s.Background(theme.AccentSoftHov)),
	)))
	el.Children(func() {
		ui.Icon(navIcon(item.ID)).Style(
			s.Width(18), s.Height(18),
			s.TextColor(func() style.Color {
				if isActive() {
					return theme.Accent
				}
				return theme.InkSoft
			}),
		)
		ui.Text(item.Label).Style(
			s.Grow(1),
			s.Font(theme.FontFamily),
			s.FontSize(13.5),
			s.FontWeight(func() style.Weight {
				if isActive() {
					return style.Weight(theme.WeightActive)
				}
				return style.Weight(theme.WeightButton)
			}),
			s.TextColor(func() style.Color {
				if isActive() {
					return theme.Accent
				}
				return theme.InkSoft
			}),
			s.TextAlign(s.Start),
			s.NoWrap(true),
		)
	})
	return el
}

func deviceCard(a *app.App) ui.Element {
	phase := func() app.Phase { return a.UI.Phase.Get() }
	mode := func() app.Mode { return a.UI.Mode.Get() }
	connected := func() bool { return phase() == app.PhaseConnected }
	syncing := func() bool { return a.UI.Pending.Get()[app.KeySync] }

	card := ui.Column().
		Style(
			s.Width(s.Fill),
			s.Padding(12, 12),
			s.Gap(6),
			s.Background(theme.Card),
			s.Radius(12),
			s.BorderWidth(1),
			s.BorderColor(theme.Line),
		).
		Style(s.Dynamic(func() s.Attr {
			if phase() == app.PhaseReconnecting {
				return s.BorderColor(theme.Warning)
			}
			return s.BorderColor(theme.Line)
		}))

	card.Children(func() {
		ui.Row().Style(s.Gap(7), s.Align(s.Center)).Children(func() {
			ui.Dynamic(func() {
				tone, _, _ := statusFor(mode(), phase())
				components.StatusDot(tone)
			})
			ui.Text(func() string {
				_, label, _ := statusFor(mode(), phase())
				return label
			}).Style(
				s.Font(theme.FontFamily), s.FontSize(11.5), s.FontWeight(theme.WeightActive),
				s.TextColor(func() style.Color {
					tone, _, _ := statusFor(mode(), phase())
					fg, _, _ := components.ToneColors(tone)
					return fg
				}),
			)
		})
		ui.Text(func() string {
			if d := a.UI.Device.Get(); d.Name != "" {
				return content.DisplayName(d.Name)
			}
			return content.DeviceName
		}).Style(
			// 12.5 / 620 keeps "HONOR CHOICE Earbuds X8i" on one line inside
			// the 194 px card interior; longer names still wrap to two lines.
			s.Font(theme.FontFamily), s.FontSize(12.5), s.FontWeight(theme.WeightStrong),
			s.LineHeight(1.3), s.LetterSpacing(-0.1), s.TextColor(theme.Ink), s.MaxLines(2),
		)
		ui.Text(func() string {
			switch {
			case phase() == app.PhaseReconnecting:
				return "Retrying in the background"
			case !connected():
				return "Waiting for connection"
			case mode() == app.ModeDemo:
				return content.HomeLinkDemoTransport
			default:
				return content.HomeLinkTransportValue
			}
		}).Style(s.Font(theme.FontFamily), s.FontSize(11.5), s.FontWeight(theme.WeightInput), s.TextColor(theme.InkMuted))

		ui.Row().Style(s.Gap(6), s.Align(s.Center), s.Padding(4, 0, 0, 0)).Children(func() {
			ui.Box().Style(s.Grow(1)).Children(func() {
				syncButton(a, connected, syncing)
			})
			components.IconAction(components.IconActionProps{
				Icon:     icons.Switch,
				Label:    content.SidebarSwitch,
				Tooltip:  content.SidebarSwitchHint,
				OnClick:  a.Disconnect,
				Disabled: func() bool { return phase() == app.PhaseConnecting },
			})
		})
	})
	return card
}

func syncButton(a *app.App, connected, syncing func() bool) ui.Element {
	el := ui.ButtonBase().
		Label(content.SidebarSync).
		Tooltip(content.SidebarSyncHint).
		Disabled(func() bool { return !connected() || syncing() }).
		OnClick(a.Sync).
		FocusRingOffset(1)
	el.BaseStyle(
		s.Width(s.Fill),
		s.Height(34),
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Gap(6),
		s.Padding(0, 10),
		s.Radius(8),
		s.Background(theme.CardSoft),
		s.BorderWidth(1),
		s.BorderColor(theme.LineSoft),
		s.Hover(s.Background(theme.CardSoftHover)),
		s.Pressed(s.Background(theme.CardSoft)),
		s.Cursor(s.CursorPointer),
		s.Disabled(s.Cursor(s.CursorDefault)),
	)
	el.Children(func() {
		ui.Dynamic(func() {
			if syncing() {
				ui.Spinner().Style(s.Width(14), s.Height(14), s.TextColor(theme.Accent))
				ui.Text(content.SidebarSyncBusy).Style(s.Font(theme.FontFamily), s.FontSize(12.5), s.FontWeight(theme.WeightButton), s.TextColor(theme.InkSoft))
				return
			}
			ui.Icon(icons.Refresh).Style(s.Width(14), s.Height(14), s.TextColor(theme.InkSoft))
			ui.Text(content.SidebarSync).Style(s.Font(theme.FontFamily), s.FontSize(12.5), s.FontWeight(theme.WeightButton), s.TextColor(theme.Ink))
		})
	})
	return el
}
