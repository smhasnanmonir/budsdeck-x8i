package shortcuts

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"budsdeck/internal/app"
	"budsdeck/internal/content"
	"budsdeck/internal/profile"
	"budsdeck/internal/ui/components"
	"budsdeck/internal/ui/theme"
)

func gestureChoices(g profile.GestureSetting) []components.Choice {
	options := content.GestureOptions(g)
	out := make([]components.Choice, len(options))
	for i, opt := range options {
		out[i] = components.Choice{Value: opt.Value, Label: opt.Label}
	}
	return out
}

// gestureRow is one editable shortcut: left/right badge, label and a
// dropdown that shows the last confirmed value.
func gestureRow(a *app.App, g profile.GestureSetting) ui.Element {
	pending := func() bool { return a.UI.Pending.Get()[app.GesturePendingKey(g)] }
	offline := func() bool { return a.UI.Phase.Get() != app.PhaseConnected }
	value := func() uint32 { return a.UI.State.Get().Gestures.Value(g) }
	letter := "L"
	if g == profile.GestureTap2Right || g == profile.GestureTap3Right {
		letter = "R"
	}
	return ui.Row().
		Style(s.Width(s.Fill), s.Padding(8, 10), s.Gap(12), s.Align(s.Center)).
		Children(func() {
			components.SideBadge(letter)
			ui.Column().Style(s.Grow(1), s.Gap(1), s.MinWidth(0)).Children(func() {
				ui.Text(content.GestureRowHeading(g)+" earbud").Style(
					s.Font(theme.FontFamily), s.FontSize(14.5), s.FontWeight(theme.WeightActive), s.TextColor(theme.Ink),
				)
				ui.Text(content.GestureRowSub(g)).Style(
					s.Font(theme.FontFamily), s.FontSize(11.5), s.FontWeight(theme.WeightInput), s.TextColor(theme.InkMuted),
				)
			})
			components.SelectRow(components.SelectRowProps{
				Label:    content.GestureAccessLabel(g),
				Choices:  gestureChoices(g),
				Value:    value,
				Pending:  pending,
				Disabled: offline,
				OnChoose: func(v uint32) { a.SetGesture(g, v) },
			})
		})
}

func tapTab(a *app.App) {
	for _, group := range content.TapGroups {
		ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			groupHeading(group.Title)
			listCard(func() {
				gestureRow(a, group.Left)
				rowDivider()
				gestureRow(a, group.Right)
			})
		})
	}
}

func holdTab(a *app.App) {
	pending := func() bool { return a.UI.Pending.Get()[app.KeyHold] }
	offline := func() bool { return a.UI.Phase.Get() != app.PhaseConnected }
	gestures := func() profile.GestureStates { return a.UI.State.Get().Gestures }
	hold := func() profile.HoldModes { return a.UI.State.Get().Hold }

	// Press and hold action: Noise control or None.
	ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		groupHeading(content.ShortcutsHoldRow)
		listCard(func() {
			for i, action := range content.HoldActions {
				act := action
				if i > 0 {
					rowDivider()
				}
				components.RadioRow(components.RadioRowProps{
					Title:       act.Label,
					Description: act.Description,
					Label:       fmt.Sprintf("Press and hold: %s", act.Label),
					Selected:    func() bool { return gestures().Hold == act.Value },
					Pending:     pending,
					Disabled:    offline,
					OnSelect:    func() { a.SetGesture(profile.GestureHold, act.Value) },
				})
			}
		})
	})

	// Noise control modes in the cycle.
	ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		groupHeading(content.ShortcutsHoldModesTitle)
		listCard(func() {
			for i, mode := range content.HoldModes {
				m := mode
				if i > 0 {
					rowDivider()
				}
				components.CheckRow(components.CheckRowProps{
					Title:          m.Title,
					Description:    m.Description,
					Checked:        func() bool { return hold().Has(m.Mode) },
					Pending:        pending,
					Disabled:       func() bool { return offline() || !hold().CanToggle(m.Mode) },
					DisabledReason: content.ShortcutsHoldModesBlockedHint,
					OnToggle:       func() { a.ToggleHoldMode(m.Mode) },
				})
			}
			rowDivider()
			ui.Column().Style(s.Padding(10, 12, 8, 10), s.Gap(4)).Children(func() {
				ui.Text(func() string { return content.ShortcutsCyclePrefix + content.HoldCycleSummary(hold()) }).Style(
					s.Font(theme.FontFamily), s.FontSize(12.5), s.FontWeight(theme.WeightActive), s.TextColor(theme.InkSoft),
				)
				ui.Text(content.ShortcutsHoldModesHint).Style(
					s.Font(theme.FontFamily), s.FontSize(12), s.FontWeight(theme.WeightBody), s.LineHeight(1.45), s.TextColor(theme.InkMuted),
				)
			})
		})
	})
}
