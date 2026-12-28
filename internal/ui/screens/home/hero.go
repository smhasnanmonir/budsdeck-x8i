package home

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"budsdeck/internal/app"
	"budsdeck/internal/content"
	"budsdeck/internal/earbuds"
	"budsdeck/internal/profile"
	"budsdeck/internal/ui/art"
	"budsdeck/internal/ui/components"
	"budsdeck/internal/ui/icons"
	"budsdeck/internal/ui/theme"
)

// heroCard is the top of Home: product title, a plain status-and-model line,
// two navigational actions, the original earbuds illustration and the battery
// strip.
func heroCard(a *app.App) ui.Element {
	card := ui.Column().
		Style(
			s.Width(s.Fill),
			s.Background(theme.Card),
			s.Radius(14),
			s.BorderWidth(1),
			s.BorderColor(theme.Line),
			s.Overflow(s.Clip),
		)

	card.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Padding(22, 10, 18, 28), s.Gap(8)).Children(func() {
				ui.Text(profile.DeviceName).Style(
					s.Font(theme.FontFamily),
					s.FontSize(26),
					s.FontWeight(theme.WeightTitle),
					s.LineHeight(1.1),
					s.LetterSpacing(-0.8),
					s.TextColor(theme.Ink),
					s.MaxWidth(440),
				)
				statusLine(a)
				ui.Text(content.HomeHeroSummary).Style(
					s.Font(theme.FontFamily),
					s.FontSize(13.5),
					s.FontWeight(theme.WeightBody),
					s.LineHeight(1.5),
					s.TextColor(theme.InkSoft),
					s.MaxWidth(410),
				)
				ui.Row().Style(s.Gap(8), s.Wrap(true), s.Padding(4, 0, 0, 0)).Children(func() {
					components.SecondaryAction(content.HomeFindAction, icons.Ring, func() {
						a.SetPage(app.PageFind)
					})
					components.SecondaryAction(content.HomeSettingsAction, icons.Settings, func() {
						a.SetPage(app.PageSettings)
					})
				})
			})
			ui.Box().Style(s.Width(330), s.Height(240), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Image(art.HeroBuds).Style(s.Width(320), s.Height(240))
			})
		})
		batteryStrip(a)
	})
	return card
}

// statusLine replaces the old row of chips with one plain line: a coloured
// dot, the connection state, and the model/profile metadata.
func statusLine(a *app.App) ui.Element {
	return ui.Row().Style(s.Gap(7), s.Align(s.Center), s.Wrap(true)).Children(func() {
		ui.Dynamic(func() {
			label := content.StatusDemo
			tone := components.ToneAccent
			if a.UI.Mode.Get() != app.ModeDemo {
				label = content.StatusConnected
				tone = components.ToneSuccess
			}
			fg, _, _ := components.ToneColors(tone)
			components.StatusDot(tone)
			ui.Text(label).Style(
				s.Font(theme.FontFamily), s.FontSize(12.5), s.FontWeight(theme.WeightActive), s.TextColor(fg),
			)
		})
		components.Dot()
		ui.Text(profile.Model+" · Profile "+profile.ProductID).Style(
			s.Font(theme.FontFamily), s.FontSize(12.5), s.FontWeight(theme.WeightInput),
			s.TextColor(theme.InkMuted), s.FontFeatures("tnum"),
		)
	})
}

func batteryStrip(a *app.App) ui.Element {
	return ui.Box().Style(s.Padding(0, 20, 18, 20)).Children(func() {
		ui.Column().
			Style(s.Width(s.Fill), s.Padding(12, 14), s.Gap(8), s.Radius(10), s.Background(theme.CardSoft), s.BorderWidth(1), s.BorderColor(theme.LineSoft)).
			Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
					ui.Text(content.HomeBatteryLabel).Style(theme.Micro(10))
					ui.Spacer()
					ui.Text(content.HomeBatteryHint).Style(
						s.Font(theme.FontFamily), s.FontSize(11.5), s.FontWeight(theme.WeightInput), s.TextColor(theme.InkMuted),
					)
				})
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
					batteryTile(a, "L", content.BatteryLeft, func(b earbuds.Battery) uint8 { return b.Left })
					verticalRule()
					batteryTile(a, "R", content.BatteryRight, func(b earbuds.Battery) uint8 { return b.Right })
					verticalRule()
					batteryTile(a, "", content.BatteryCase, func(b earbuds.Battery) uint8 { return b.Case })
				})
			})
	})
}

func verticalRule() ui.Element {
	return ui.Box().Style(s.Width(1), s.Height(40), s.Background(theme.Line), s.AlignSelf(s.Center))
}

func batteryTile(a *app.App, letter, label string, pick func(earbuds.Battery) uint8) ui.Element {
	percent := func() uint8 { return pick(a.UI.State.Get().Battery) }
	reported := func() bool { return percent() > 0 }
	color := func() s.Color {
		p := percent()
		if p == 0 {
			return theme.InkFaint
		}
		if p <= 10 {
			return theme.Danger
		}
		if p <= 20 {
			return theme.Warning
		}
		return theme.Ink
	}
	return ui.Row().Style(s.Grow(1), s.Padding(0, 10), s.Gap(9), s.Align(s.Center)).Children(func() {
		ui.Box().
			Style(s.Width(30), s.Height(30), s.Radius(7), s.Background(theme.Card), s.BorderWidth(1), s.BorderColor(theme.Line), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true)).
			Children(func() {
				if letter != "" {
					ui.Text(letter).Style(s.Font(theme.FontFamily), s.FontSize(12), s.FontWeight(theme.WeightLabel), s.TextColor(theme.InkSoft))
				} else {
					ui.Icon(icons.Case).Style(s.Width(16), s.Height(16), s.TextColor(theme.InkSoft))
				}
			})
		ui.Column().Style(s.Grow(1), s.Gap(3), s.MinWidth(0)).Children(func() {
			ui.Text(label).Style(s.Font(theme.FontFamily), s.FontSize(12), s.FontWeight(theme.WeightButton), s.TextColor(theme.InkMuted))
			ui.Row().Style(s.Gap(8), s.Align(s.Baseline)).Children(func() {
				ui.Dynamic(func() {
					if !reported() {
						ui.Text("—").Style(theme.Numeric(24, theme.WeightLabel), s.TextColor(theme.InkFaint))
						ui.Text(content.HomeBatteryUnreported).Style(s.Font(theme.FontFamily), s.FontSize(11.5), s.FontWeight(theme.WeightInput), s.TextColor(theme.InkMuted))
						return
					}
					ui.Text(strconv.Itoa(int(percent()))+"%").Style(theme.Numeric(25, theme.WeightLabel), s.TextColor(color()))
				})
			})
			// Tiny level bar kept at a fixed height so tiles align.
			ui.Box().Style(s.Width(s.Fill), s.MaxWidth(132), s.Height(5), s.Radius(999), s.Background(theme.Line), s.Overflow(s.Clip), s.Margin(3, 0, 0, 0)).Children(func() {
				ui.Box().Style(
					s.Height(5),
					s.Radius(999),
					s.Background(func() s.Color { return color() }),
					s.Width(func() s.Length {
						p := int(percent())
						if p > 100 {
							p = 100
						}
						return s.Percent(float32(p))
					}),
				)
			})
		})
	})
}
