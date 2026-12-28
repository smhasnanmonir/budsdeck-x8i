// Package connect is the welcome screen shown while no earbuds are connected:
// paired-device list, scan, and the built-in demo entry point.
package connect

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"budsdeck/internal/app"
	"budsdeck/internal/content"
	"budsdeck/internal/profile"
	"budsdeck/internal/ui/art"
	"budsdeck/internal/ui/banners"
	"budsdeck/internal/ui/components"
	"budsdeck/internal/ui/icons"
	"budsdeck/internal/ui/theme"
)

// Screen renders the full-window connect experience.
func Screen(a *app.App) {
	c := ui.Current()
	bar := c.TitleBar()
	ui.ScrollView().
		Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(theme.Canvas)).
		Children(func() {
			ui.Column().
				Style(
					s.Width(s.Fill),
					s.MaxWidth(1160),
					s.AlignSelf(s.Center),
					s.Padding(func() s.Edges {
						b := bar.Get()
						return s.Pad(b.Bottom+20, 34, 26, 34)
					}),
					s.Gap(16),
				).
				Children(func() {
					topRow()
					heroCard()
					connectingStrip(a)
					banners.Slot(a)
					contentRow(a)
					footNote()
				})
		})
}

func topRow() ui.Element {
	return ui.Row().
		DragWindow().
		Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12)).
		Children(func() {
			components.BrandLockup()
			ui.Spacer()
			ui.Row().Style(s.Gap(7), s.Align(s.Center), s.Padding(0, 12, 0, 0)).Children(func() {
				ui.Icon(icons.Lock).Style(s.Width(13), s.Height(13), s.TextColor(theme.InkFaint))
				ui.Text(content.ConnectBrandNote).Style(
					s.Font(theme.FontFamily), s.FontSize(12), s.FontWeight(theme.WeightInput), s.TextColor(theme.InkMuted),
				)
			})
		})
}

func heroCard() ui.Element {
	return ui.Box().
		Style(
			s.Width(s.Fill),
			s.Background(theme.Card),
			s.BorderWidth(1),
			s.BorderColor(theme.Line),
			s.Radius(14),
			s.Overflow(s.Clip),
		).
		Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Padding(28, 12, 28, 32), s.Gap(10)).Children(func() {
					ui.Text(content.ConnectTitle).Style(
						s.Font(theme.FontFamily),
						s.FontSize(28),
						s.FontWeight(theme.WeightTitle),
						s.LineHeight(1.15),
						s.LetterSpacing(-0.7),
						s.TextColor(theme.Ink),
						s.MaxWidth(460),
					)
					ui.Text(content.ConnectSubtitle).Style(
						s.Font(theme.FontFamily),
						s.FontSize(14),
						s.FontWeight(theme.WeightBody),
						s.LineHeight(1.5),
						s.TextColor(theme.InkSoft),
						s.MaxWidth(440),
					)
					ui.Row().Style(s.Gap(7), s.Align(s.Center), s.Wrap(true), s.Padding(4, 0, 0, 0)).Children(func() {
						ui.Text(content.HomeLinkTransportValue).Style(
							s.Font(theme.FontFamily), s.FontSize(12.5), s.FontWeight(theme.WeightButton), s.TextColor(theme.InkSoft),
						)
						components.Dot()
						ui.Text(profile.DeviceName+" · "+profile.Model).Style(
							s.Font(theme.FontFamily), s.FontSize(12.5), s.FontWeight(theme.WeightInput), s.TextColor(theme.InkMuted),
						)
					})
				})
				ui.Box().Style(s.Width(360), s.Height(260), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Image(art.HeroBuds).Style(s.Width(334), s.Height(250))
				})
			})
		})
}

func connectingStrip(a *app.App) {
	ui.Show(
		func() bool { return a.UI.Phase.Get() == app.PhaseConnecting },
		func() {
			ui.Row().
				Style(
					s.Width(s.Fill), s.Padding(10, 14), s.Gap(10), s.Align(s.Center),
					s.Radius(8), s.Background(theme.AccentSoft), s.BorderWidth(1), s.BorderColor(theme.AccentLine),
				).
				Children(func() {
					ui.Spinner().Style(s.Width(16), s.Height(16), s.TextColor(theme.Accent))
					ui.Text(content.StatusConnecting).Style(
						s.Font(theme.FontFamily), s.FontSize(13), s.FontWeight(theme.WeightStrong), s.TextColor(theme.Ink),
					)
					components.Dot()
					ui.Text(content.ConnectProgress).Style(
						s.Font(theme.FontFamily), s.FontSize(12.5), s.FontWeight(theme.WeightBody), s.TextColor(theme.InkSoft),
					)
				})
		},
	)
}

func contentRow(a *app.App) ui.Element {
	return ui.Row().Style(s.Width(s.Fill), s.Align(s.Start), s.Gap(16)).Children(func() {
		ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			pairedCard(a)
		})
		ui.Column().Style(s.Width(320), s.NoShrink(true), s.Gap(12)).Children(func() {
			demoCard(a)
			components.InfoNote(icons.Info, "One app at a time", content.ConnectDeviceTip, components.ToneNeutral)
		})
	})
}

func pairedCard(a *app.App) ui.Element {
	return components.Card(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12)).Children(func() {
			ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
				components.CardTitle(content.ConnectPairedSection)
				ui.Text(content.ConnectPairedCaption).Style(s.Font(theme.FontFamily), s.FontSize(12.5), s.FontWeight(theme.WeightBody), s.TextColor(theme.InkMuted))
			})
			scanButton(a)
		})
		ui.DynamicOnFunc(
			func() string { return a.UI.ScanError.Get() },
			func(msg string) {
				if msg == "" {
					return
				}
				components.InfoNote(icons.Alert, "Couldn't list paired devices", msg, components.ToneWarning)
			},
			func(x, y string) bool { return x == y },
		)
		ui.Show(
			func() bool { return len(visibleDevices(a)) > 0 },
			func() {
				ui.Column().Style(s.Gap(6)).Children(func() {
					ui.For(
						func() []transportDevice { return visibleDevices(a) },
						func(d transportDevice) string { return d.ID },
						deviceRow(a),
					)
				})
			},
		)
		ui.Show(
			func() bool {
				_, recommended, others := splitDevices(a.UI.Devices.Get())
				return len(recommended) == 0 && len(others) > 0 && !a.UI.ShowAllDevices.Get()
			},
			func() {
				components.InfoNote(icons.Info, content.ConnectNoX8iTitle, content.ConnectNoX8iBody, components.ToneNeutral)
			},
		)
		ui.Show(
			func() bool {
				_, _, others := splitDevices(a.UI.Devices.Get())
				return len(others) > 0
			},
			func() {
				otherDevicesToggle(a)
				ui.Text(content.ConnectOtherNote).Style(
					s.Font(theme.FontFamily), s.FontSize(12), s.FontWeight(theme.WeightAccent), s.LineHeight(1.4), s.TextColor(theme.InkMuted),
				)
			},
		)
		ui.Show(
			func() bool { return len(a.UI.Devices.Get()) == 0 && a.UI.Scanning.Get() },
			func() {
				ui.Row().Style(s.Padding(16, 4), s.Gap(10), s.Align(s.Center)).Children(func() {
					ui.Spinner().Style(s.Width(16), s.Height(16), s.TextColor(theme.Accent))
					ui.Text(content.ConnectScanningLine).Style(s.Font(theme.FontFamily), s.FontSize(13), s.FontWeight(theme.WeightInput), s.TextColor(theme.InkMuted))
				})
			},
		)
		ui.Show(
			func() bool {
				return len(a.UI.Devices.Get()) == 0 && !a.UI.Scanning.Get() && a.UI.ScanError.Get() == ""
			},
			emptyState,
		)
	})
}

// splitDevices separates supported X8i entries from other paired devices.
func splitDevices(devs []transportDevice) (all, recommended, others []transportDevice) {
	all = devs
	for _, d := range devs {
		if d.Recommended {
			recommended = append(recommended, d)
		} else {
			others = append(others, d)
		}
	}
	return all, recommended, others
}

// visibleDevices shows X8i entries and reveals other paired devices only when
// the user asks for them, so common machines stay uncluttered.
func visibleDevices(a *app.App) []transportDevice {
	all, recommended, _ := splitDevices(a.UI.Devices.Get())
	if len(recommended) > 0 && !a.UI.ShowAllDevices.Get() {
		return recommended
	}
	return all
}

func otherDevicesToggle(a *app.App) ui.Element {
	count := func() int {
		_, _, others := splitDevices(a.UI.Devices.Get())
		return len(others)
	}
	show := func() bool { return a.UI.ShowAllDevices.Get() }
	label := func() string {
		if show() {
			return content.ConnectHideOthers
		}
		return fmt.Sprintf("%s (%d)", content.ConnectShowOthers, count())
	}
	el := ui.ButtonBase().
		Label(label).
		OnClick(func() { a.UI.ShowAllDevices.Set(!show()) })
	el.BaseStyle(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Start), s.Gap(5),
		// The negative left margin cancels the padding so the label starts on
		// the card's content edge while the hover pill still has breathing room.
		s.Padding(4, 6), s.Margin(0, 0, 0, -6), s.Radius(6), s.Background(s.Transparent),
		s.Hover(s.Background(theme.CardSoftHover)), s.Cursor(s.CursorPointer),
	)
	el.Children(func() {
		ui.Text(label).Style(s.Font(theme.FontFamily), s.FontSize(12.5), s.FontWeight(theme.WeightButton), s.TextColor(theme.Accent))
		ui.Icon(icons.ChevronDown).Style(
			s.Width(14), s.Height(14), s.TextColor(theme.Accent),
			s.Rotate(func() float32 {
				if show() {
					return 180
				}
				return 0
			}),
		)
	})
	return el
}

func scanButton(a *app.App) ui.Element {
	busy := func() bool { return a.UI.Scanning.Get() }
	el := ui.ButtonBase().
		Label(content.ConnectScan).
		Disabled(busy).
		OnClick(a.ScanDevices)
	el.BaseStyle(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center), s.Gap(6),
		s.Padding(6, 11), s.MinHeight(34), s.Radius(8),
		s.Background(theme.Card), s.BorderWidth(1), s.BorderColor(theme.Line),
		s.Hover(s.Background(theme.CardSoftHover)),
		s.Cursor(s.CursorPointer),
		s.Disabled(s.Cursor(s.CursorDefault)),
	)
	el.Children(func() {
		ui.Dynamic(func() {
			if busy() {
				ui.Spinner().Style(s.Width(14), s.Height(14), s.TextColor(theme.Accent))
				ui.Text(content.ConnectScanning).Style(s.Font(theme.FontFamily), s.FontSize(12.5), s.FontWeight(theme.WeightButton), s.TextColor(theme.InkMuted))
				return
			}
			ui.Icon(icons.Refresh).Style(s.Width(15), s.Height(15), s.TextColor(theme.InkSoft))
			ui.Text(content.ConnectScan).Style(s.Font(theme.FontFamily), s.FontSize(12.5), s.FontWeight(theme.WeightButton), s.TextColor(theme.Ink))
		})
	})
	return el
}

func emptyState() {
	ui.Column().Style(s.Width(s.Fill), s.Padding(22, 12), s.Gap(6), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		ui.Icon(icons.Bluetooth).Style(s.Width(24), s.Height(24), s.TextColor(theme.InkFaint))
		ui.Text(content.ConnectEmptyTitle).Style(
			s.Font(theme.FontFamily), s.FontSize(14.5), s.FontWeight(theme.WeightStrong), s.TextColor(theme.Ink),
		)
		ui.Text(content.ConnectEmptyBody).Style(
			theme.Body(13), s.TextAlign(s.Center), s.MaxWidth(430),
		)
	})
}

func footNote() ui.Element {
	return ui.Row().Style(s.Width(s.Fill), s.Gap(7), s.Align(s.Start), s.Padding(2, 6, 0, 6)).Children(func() {
		ui.Icon(icons.Lock).Style(s.Width(13), s.Height(13), s.TextColor(theme.InkFaint), s.Margin(2, 0, 0, 0), s.NoShrink(true))
		ui.Text(content.ConnectFootNote).Style(
			s.Font(theme.FontFamily), s.FontSize(12), s.FontWeight(theme.WeightBody), s.LineHeight(1.5), s.TextColor(theme.InkMuted),
		)
	})
}
