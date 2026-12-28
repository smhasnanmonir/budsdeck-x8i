// Package home is the dashboard: the device hero with battery, noise control,
// spatial audio and connection details.
package home

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"budsdeck/internal/app"
	"budsdeck/internal/content"
	"budsdeck/internal/profile"
	"budsdeck/internal/ui/components"
	"budsdeck/internal/ui/icons"
	"budsdeck/internal/ui/theme"
)

// Screen renders the Home dashboard.
func Screen(a *app.App) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(14)).Children(func() {
		heroCard(a)
		noiseCard(a)
		spatialCard(a)
		connectionStrip(a)
	})
}

func noiseIcon(mode profile.NoiseMode) *ui.SVG {
	switch mode {
	case profile.NoiseCancelling:
		return icons.NoiseANC
	case profile.NoiseAwareness:
		return icons.NoiseAware
	default:
		return icons.NoiseOff
	}
}

func noiseCard(a *app.App) ui.Element {
	pending := func() bool { return a.UI.Pending.Get()[app.KeyNoise] }
	offline := func() bool { return a.UI.Phase.Get() != app.PhaseConnected }
	inactive := func() bool { return pending() || offline() }
	noise := func() profile.NoiseState { return a.UI.State.Get().Noise }
	ancOn := func() bool { return noise().Mode == profile.NoiseCancelling }

	card := components.Card(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(14), s.Align(s.Center)).Children(func() {
			ui.Column().Style(s.Grow(1), s.Gap(2), s.MinWidth(0)).Children(func() {
				components.CardTitle(content.HomeNoiseTitle)
				ui.Text(content.HomeNoiseSubtitle).Style(theme.Body(13))
			})
			ui.Row().Style(s.Gap(7), s.Align(s.Center), s.NoShrink(true)).Children(func() {
				ui.Show(pending, func() {
					ui.Spinner().Style(s.Width(14), s.Height(14), s.TextColor(theme.Accent))
				})
				ui.Text(func() string { return content.NoiseSummary(noise()) }).Style(
					s.Font(theme.FontFamily), s.FontSize(12.5), s.FontWeight(theme.WeightActive),
					s.TextColor(theme.Accent), s.NoWrap(true), s.FontFeatures("tnum"),
				)
			})
		})

		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Stretch)).Children(func() {
			for _, option := range content.NoiseModes {
				opt := option
				components.OptionTile(components.OptionTileProps{
					Icon:     noiseIcon(opt.Mode),
					Title:    opt.Label,
					Hint:     opt.Description,
					Selected: func() bool { return noise().Mode == opt.Mode },
					Pending:  pending,
					Disabled: offline,
					OnSelect: func() {
						a.SetNoise(opt.Mode, noise().Level)
					},
				}).Style(s.Grow(1))
			}
		})

		ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Center), s.Wrap(true)).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(200), s.Gap(2)).Children(func() {
				ui.Text(content.HomeNoiseDepth).Style(theme.Title(14))
				ui.Text(func() string {
					if ancOn() {
						return content.HomeNoiseDepthSub
					}
					return content.HomeNoiseDepthOff
				}).Style(
					s.Font(theme.FontFamily), s.FontSize(12.5), s.FontWeight(theme.WeightBody),
					s.TextColor(func() s.Color {
						if ancOn() {
							return theme.InkMuted
						}
						return theme.InkFaint
					}),
				)
			})
			opts := make([]components.SegmentOption, 0, len(content.ANCLevels))
			for _, level := range content.ANCLevels {
				lv := level
				opts = append(opts, components.SegmentOption{
					Label:    lv.Label,
					Selected: func() bool { return noise().Level == lv.Level },
					Disabled: func() bool { return inactive() || !ancOn() },
					OnSelect: func() {
						a.SetNoise(profile.NoiseCancelling, lv.Level)
					},
				})
			}
			components.Segmented(opts)
		})
	})
	return card
}

func spatialCard(a *app.App) ui.Element {
	pending := func() bool { return a.UI.Pending.Get()[app.KeySpatial] }
	offline := func() bool { return a.UI.Phase.Get() != app.PhaseConnected }
	switches := func() profile.SwitchStates { return a.UI.State.Get().Switches }
	blockers := func() []profile.SwitchID { return switches().ActiveConflicts(profile.SwitchSpatial) }
	blocked := func() bool { return len(blockers()) > 0 }

	card := components.Card(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Center), s.Wrap(true)).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(220), s.Gap(2)).Children(func() {
				components.CardTitle(content.HomeSpatialTitle)
				ui.Text(content.HomeSpatialSub).Style(theme.Body(13))
			})
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Show(pending, func() {
					ui.Spinner().Style(s.Width(14), s.Height(14), s.TextColor(theme.Accent))
				})
				components.Segmented([]components.SegmentOption{
					{
						Label:       content.HomeSpatialOn,
						AccessLabel: "Spatial audio on",
						Selected:    func() bool { return switches().Spatial },
						Disabled:    func() bool { return pending() || offline() || blocked() },
						OnSelect:    func() { a.SetSwitch(profile.SwitchSpatial, true) },
					},
					{
						Label:       content.HomeSpatialOff,
						AccessLabel: "Spatial audio off",
						Selected:    func() bool { return !switches().Spatial },
						Disabled:    func() bool { return pending() || offline() },
						OnSelect:    func() { a.SetSwitch(profile.SwitchSpatial, false) },
					},
				})
			})
		})
		// Blocked hint with a shortcut to Settings.
		ui.Row().
			Hidden(func() bool { return !blocked() || offline() }).
			Style(s.Gap(7), s.Align(s.Center), s.Wrap(true)).
			Children(func() {
				ui.Icon(icons.Alert).Style(s.Width(14), s.Height(14), s.TextColor(theme.Warning))
				ui.Text(func() string { return content.SpatialBlockedMessage(blockers()) }).Style(
					s.Font(theme.FontFamily), s.FontSize(12.5), s.FontWeight(theme.WeightInput),
					s.LineHeight(1.4), s.TextColor(theme.Warning), s.Grow(1), s.MinWidth(220),
				)
				link := components.TextLink(content.HomeSpatialOpenSettings, icons.ArrowRight, func() {
					a.SetPage(app.PageSettings)
				})
				// Cancel the link's own right padding so its arrow lines up
				// with the card's content edge above.
				link.Style(s.Margin(0, -6, 0, 0))
			})
		// Calm explanation when nothing blocks the choice.
		ui.Row().
			Hidden(func() bool { return blocked() || offline() }).
			Style(s.Gap(6), s.Align(s.Center)).
			Children(func() {
				ui.Icon(icons.Info).Style(s.Width(13), s.Height(13), s.TextColor(theme.InkFaint))
				ui.Text(content.HomeSpatialConflict).Style(
					s.Font(theme.FontFamily), s.FontSize(12.5), s.FontWeight(theme.WeightBody), s.TextColor(theme.InkMuted),
				)
			})
	})
	return card
}

func connectionStrip(a *app.App) ui.Element {
	transport := func() string {
		if a.UI.Mode.Get() == app.ModeDemo {
			return content.HomeLinkDemoTransport
		}
		return content.HomeLinkTransportValue
	}
	lastSync := func() string {
		t := a.UI.SyncedAt.Get()
		if t.IsZero() {
			return "—"
		}
		return t.Format("15:04")
	}
	cell := func(label string, value func() string) ui.Element {
		return ui.Column().Style(s.Grow(1), s.MinWidth(110), s.Gap(2)).Children(func() {
			ui.Text(strings.ToUpper(label)).Style(theme.Micro(10))
			ui.Text(value).Style(
				s.Font(theme.FontFamily), s.FontSize(13), s.FontWeight(theme.WeightStrong),
				s.TextColor(theme.Ink), s.NoWrap(true), s.FontFeatures("tnum"),
			)
		})
	}
	sep := func() ui.Element {
		return ui.Box().Style(s.Width(1), s.Height(26), s.Background(theme.Line), s.AlignSelf(s.Center))
	}

	return ui.Row().
		Style(
			s.Width(s.Fill), s.Padding(10, 14), s.Gap(14), s.Align(s.Center), s.Wrap(true),
			s.Background(theme.Card), s.Radius(12), s.BorderWidth(1), s.BorderColor(theme.Line),
		).
		Children(func() {
			cell(content.HomeLinkTransport, transport)
			sep()
			cell(content.HomeLinkModel, func() string { return profile.Model })
			sep()
			cell(content.HomeLinkProfile, func() string { return "X8i · " + profile.ProductID })
			sep()
			cell(content.HomeLinkLastSync, lastSync)
		})
}
