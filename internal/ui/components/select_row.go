package components

import (
	"github.com/egoist/mygo/style"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"budsdeck/internal/content"
	"budsdeck/internal/ui/icons"
	"budsdeck/internal/ui/theme"
)

// Choice is one option of a SelectRow.
type Choice struct {
	Value uint32
	Label string
}

// SelectRowProps configures the borderless dropdown used on the Shortcuts
// screen. The trigger always shows the last confirmed value; while a change
// is in flight it shows a spinner instead of an optimistic label.
type SelectRowProps struct {
	Label    string
	Choices  []Choice
	Value    func() uint32
	Pending  func() bool
	Disabled func() bool
	OnChoose func(uint32)
}

// ChoiceLabel finds the label for a value.
func ChoiceLabel(choices []Choice, value uint32) string {
	for _, c := range choices {
		if c.Value == value {
			return c.Label
		}
	}
	return "Unknown"
}

// SelectRow renders a trigger with a popover list of choices.
func SelectRow(p SelectRowProps) ui.Element {
	open := ui.NewSignal(false)
	isDisabled := func() bool {
		if p.Pending != nil && p.Pending() {
			return true
		}
		return p.Disabled != nil && p.Disabled()
	}

	trigger := ui.ButtonBase().
		Label(p.Label).
		Tooltip(content.ChangeTooltipPrefix+p.Label).
		Disabled(isDisabled).
		OnClick(func() { open.Set(!open.Peek()) }).
		BaseStyle(
			s.Direction(s.Horizontal),
			s.Align(s.Center),
			s.Gap(5),
			s.Padding(5, 7),
			s.Radius(7),
			s.Background(s.Transparent),
			s.Cursor(s.CursorPointer),
			s.Hover(s.Background(theme.CardSoftHover)),
			s.Pressed(s.Background(theme.CardSoft)),
			s.Disabled(s.Cursor(s.CursorDefault)),
		)
	trigger.Children(func() {
		ui.Dynamic(func() {
			if p.Pending != nil && p.Pending() {
				ui.Row().Style(s.Gap(7), s.Align(s.Center), s.Padding(0, 4)).Children(func() {
					ui.Spinner().Style(s.Width(14), s.Height(14), s.TextColor(theme.Accent))
					ui.Text(content.ShortcutsConfirming).Style(s.Font(theme.FontFamily), s.FontSize(12.5), s.FontWeight(theme.WeightInput), s.TextColor(theme.InkMuted), s.NoWrap(true))
				})
				return
			}
			ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
				ui.Text(func() string { return ChoiceLabel(p.Choices, p.Value()) }).Style(
					s.Font(theme.FontFamily),
					s.FontSize(13.5),
					s.FontWeight(theme.WeightButton),
					s.TextColor(theme.Ink),
					s.NoWrap(true),
				)
				ui.Icon(icons.ChevronDown).Style(s.Width(14), s.Height(14), s.TextColor(theme.InkMuted))
			})
		})
	})

	ui.Popover(trigger, open, func(panel ui.Element) {
		panel.Style(
			s.Width(236),
			s.Padding(5),
			s.Gap(1),
			s.Radius(10),
			s.Background(theme.Card),
			s.BorderWidth(1),
			s.BorderColor(theme.Line),
			s.Shadow(s.BoxShadow{Y: 8, Blur: 24, Color: theme.ShadowLift}),
		)
		for _, choice := range p.Choices {
			c := choice
			selected := func() bool { return p.Value() == c.Value }
			ui.ButtonBase().
				Label(c.Label).
				Role(ui.RoleMenuItem).
				OnClick(func() {
					open.Set(false)
					if p.Value() != c.Value {
						p.OnChoose(c.Value)
					}
				}).
				BaseStyle(
					s.Direction(s.Horizontal),
					s.Align(s.Center),
					s.Gap(8),
					s.Padding(7, 9),
					s.Radius(6),
					s.Background(s.Transparent),
					s.Cursor(s.CursorPointer),
					s.Hover(s.Background(theme.CardSoftHover)),
					s.Checked(s.Background(theme.AccentSoft)),
				).
				Children(func() {
					ui.Text(c.Label).Style(
						s.Grow(1),
						s.Font(theme.FontFamily),
						s.FontSize(13.5),
						s.FontWeight(func() style.Weight {
							if selected() {
								return style.Weight(theme.WeightActive)
							}
							return style.Weight(theme.WeightButton)
						}),
						s.TextColor(func() style.Color {
							if selected() {
								return theme.Accent
							}
							return theme.Ink
						}),
					)
					ui.Show(selected, func() {
						ui.Icon(icons.Check).Style(s.Width(15), s.Height(15), s.TextColor(theme.Accent))
					}, func() {
						ui.Box().Style(s.Width(15), s.Height(15))
					})
				})
		}
	}, ui.Placement{Side: ui.SideBottom, Align: s.End, Offset: 6})
	return trigger
}
