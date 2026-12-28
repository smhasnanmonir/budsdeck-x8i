// Package settings is the Settings screen: the four sound-mode switches with
// their mutex hints, the dual-connection toggle, a mode summary and device
// details.
package settings

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"budsdeck/internal/app"
	"budsdeck/internal/content"
	"budsdeck/internal/profile"
	"budsdeck/internal/ui/components"
	"budsdeck/internal/ui/icons"
	"budsdeck/internal/ui/theme"
)

// sideWidth is the width of the right-hand summary column. Settings and
// Shortcuts share it so the two screens keep the same column edge.
const sideWidth = 318

func switchIcon(key string) *ui.SVG {
	switch key {
	case "bass":
		return icons.Bass
	case "game":
		return icons.Game
	case "adaptive":
		return icons.Adaptive
	default:
		return icons.Spatial
	}
}

// Screen renders Settings.
func Screen(a *app.App) {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Start), s.Gap(16)).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(8)).Children(func() {
			ui.Box().Style(s.Padding(2, 4, 2, 4)).Children(func() {
				components.SectionLabel(content.SettingsSoundSection)
			})
			for _, item := range content.SwitchOrder {
				settingCard(a, item)
			}
			ui.Box().Style(s.Padding(10, 4, 2, 4)).Children(func() {
				components.SectionLabel(content.SettingsLinkSection)
			})
			dualCard(a)
		})
		ui.Column().Style(s.Width(sideWidth), s.NoShrink(true), s.Gap(12)).Children(func() {
			summaryCard(a)
			deviceCard(a)
		})
	})
}

func settingCard(a *app.App, sc content.SwitchCopy) {
	id := sc.ID
	pendingKey := app.SwitchPendingKey(id)
	components.SettingCard(components.SettingCardProps{
		Icon:        switchIcon(sc.Icon),
		Title:       sc.Title,
		Description: sc.Description,
		On:          func() bool { return a.UI.State.Get().Switches.On(id) },
		Pending:     func() bool { return a.UI.Pending.Get()[pendingKey] },
		Blocked:     func() bool { return len(a.UI.State.Get().Switches.ActiveConflicts(id)) > 0 },
		BlockedHint: func() string { return content.BlockedByHint(a.UI.State.Get().Switches.ActiveConflicts(id)) },
		Disabled:    func() bool { return a.UI.Phase.Get() != app.PhaseConnected },
		Footnote:    footnoteFor(id),
		OnToggle:    func(on bool) { a.SetSwitch(id, on) },
	})
}

func footnoteFor(id profile.SwitchID) string {
	if id == profile.SwitchGameMode {
		return content.SettingsGameHint
	}
	return ""
}

func dualCard(a *app.App) {
	components.SettingCard(components.SettingCardProps{
		Icon:        icons.Dual,
		Title:       content.SettingsDualTitle,
		Description: content.SettingsDualDesc,
		On:          func() bool { return a.UI.State.Get().Dual },
		Pending:     func() bool { return a.UI.Pending.Get()[app.KeyDual] },
		Disabled:    func() bool { return a.UI.Phase.Get() != app.PhaseConnected },
		OnToggle:    func(on bool) { a.SetDual(on) },
	})
}

// summaryCard explains the mutex rules and shows which modes are active.
func summaryCard(a *app.App) ui.Element {
	sw := func() profile.SwitchStates { return a.UI.State.Get().Switches }
	modeRow := func(id profile.SwitchID) ui.Element {
		return ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Dynamic(func() {
				if sw().On(id) {
					components.StatusDot(components.ToneAccent)
				} else {
					components.StatusDot(components.ToneNeutral)
				}
				ui.Text(content.SwitchCopyFor(id).Title).Style(
					s.Grow(1),
					s.Font(theme.FontFamily), s.FontSize(13),
					s.FontWeight(func() s.Weight {
						if sw().On(id) {
							return s.Weight(theme.WeightStrong)
						}
						return s.Weight(theme.WeightInput)
					}),
					s.TextColor(func() s.Color {
						if sw().On(id) {
							return theme.Ink
						}
						return theme.InkMuted
					}),
				)
				if sw().On(id) {
					ui.Text("On").Style(
						s.Font(theme.FontFamily), s.FontSize(11.5), s.FontWeight(theme.WeightLabel), s.TextColor(theme.Accent),
					)
				}
			})
		})
	}
	return ui.Column().
		Style(
			s.Width(s.Fill), s.Padding(14, 16), s.Gap(8), s.Radius(12),
			s.Background(theme.Card), s.BorderWidth(1), s.BorderColor(theme.Line),
		).
		Children(func() {
			ui.Text(content.SettingsMutexTitle).Style(theme.Title(15))
			ui.Text(content.SettingsMutexBody).Style(
				s.Font(theme.FontFamily), s.FontSize(12.5), s.FontWeight(theme.WeightBody),
				s.LineHeight(1.5), s.TextColor(theme.InkSoft),
			)
			ui.Column().Style(s.Width(s.Fill), s.Padding(10, 12), s.Gap(7), s.Radius(8), s.Background(theme.CardSoft), s.BorderWidth(1), s.BorderColor(theme.LineSoft)).Children(func() {
				ui.Text(content.SettingsMutexExclusiveTitle).Style(theme.Micro(10), s.TextColor(theme.InkMuted))
				modeRow(profile.SwitchSpatial)
				modeRow(profile.SwitchDynamicBass)
				modeRow(profile.SwitchAdaptiveANC)
				ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(theme.Line), s.Margin(1, 0, 1, 0))
				ui.Text(content.SettingsMutexCompatibleTitle).Style(theme.Micro(10), s.TextColor(theme.InkMuted))
				modeRow(profile.SwitchGameMode)
			})
		})
}

// deviceCard lists the current link and offers Sync now / Change device.
func deviceCard(a *app.App) ui.Element {
	row := func(label string, value func() string, numeric bool) ui.Element {
		return ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Align(s.Start)).Children(func() {
			ui.Text(label).Style(s.Width(92), s.NoShrink(true), s.Font(theme.FontFamily), s.FontSize(12), s.FontWeight(theme.WeightInput), s.TextColor(theme.InkMuted))
			textStyle := s.Of(s.Grow(1), s.Font(theme.FontFamily), s.FontSize(12.5), s.FontWeight(theme.WeightStrong), s.TextColor(theme.Ink), s.TextAlign(s.End))
			if numeric {
				textStyle = s.Of(textStyle, s.FontFeatures("tnum"))
			}
			ui.Text(value).Style(textStyle)
		})
	}
	return ui.Column().
		Style(
			s.Width(s.Fill), s.Padding(14, 16), s.Gap(8), s.Radius(12),
			s.Background(theme.Card), s.BorderWidth(1), s.BorderColor(theme.Line),
		).
		Children(func() {
			ui.Text(content.SettingsDeviceTitle).Style(theme.Title(15))
			row(content.SettingsDeviceName, func() string {
				if d := a.UI.Device.Get(); d.Name != "" {
					return content.DisplayName(d.Name)
				}
				return "—"
			}, false)
			row(content.SettingsDeviceModel, func() string { return profile.Model }, true)
			row(content.SettingsDeviceAddress, func() string {
				d := a.UI.Device.Get()
				if d.Demo {
					return "Simulated"
				}
				if d.Address == "" {
					return "—"
				}
				return profile.AddressLabel(d.Address)
			}, true)
			row(content.SettingsDeviceProfile, func() string { return "X8i · " + profile.ProductID }, true)
			row(content.SettingsDeviceTransport, func() string {
				if a.UI.Mode.Get() == app.ModeDemo {
					return content.HomeLinkDemoTransport
				}
				return content.HomeLinkTransportValue
			}, false)
			row(content.SettingsDeviceSynced, func() string {
				t := a.UI.SyncedAt.Get()
				if t.IsZero() {
					return "—"
				}
				return t.Format("15:04")
			}, true)
			ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(theme.LineSoft), s.Margin(2, 0, 2, 0))
			ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
				// Sync now sizes to its label; Change device takes the rest of
				// the row so both fit inside the card without overflowing it.
				sync := components.SecondaryActionCompact(content.SettingsSyncNow, icons.Refresh, a.Sync)
				sync.Disabled(func() bool {
					return a.UI.Phase.Get() != app.PhaseConnected || a.UI.Pending.Get()[app.KeySync]
				})
				change := components.SecondaryActionCompact(content.SettingsSwitchDevice, icons.Switch, a.Disconnect)
				change.Style(s.Grow(1))
				change.Disabled(func() bool { return a.UI.Phase.Get() == app.PhaseConnecting })
			})
		})
}
