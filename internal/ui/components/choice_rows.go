package components

import (
	"github.com/egoist/mygo/style"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"budsdeck/internal/ui/icons"
	"budsdeck/internal/ui/theme"
)

// RadioRowProps configures a full-width radio row such as "Noise control" /
// "None" on the Press and hold tab.
type RadioRowProps struct {
	Title       string
	Description string
	Label       string
	Selected    func() bool
	Pending     func() bool
	Disabled    func() bool
	OnSelect    func()
}

// RadioRow is a selectable list row with a radio indicator at the end.
func RadioRow(p RadioRowProps) ui.Element {
	label := p.Label
	if label == "" {
		label = p.Title
	}
	busy := func() bool { return p.Pending != nil && p.Pending() }
	inactive := func() bool {
		return busy() || (p.Disabled != nil && p.Disabled())
	}
	el := ui.ButtonBase().
		Label(label).
		Role(ui.RoleRadio).
		Checked(p.Selected).
		Disabled(inactive).
		FocusRingOffset(-1).
		OnClick(func() {
			if !p.Selected() {
				p.OnSelect()
			}
		})
	el.BaseStyle(
		s.Width(s.Fill),
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Gap(12),
		s.Padding(10, 10),
		s.Radius(8),
		s.Background(s.Transparent),
		s.Hover(s.Background(theme.CardSoftHover)),
		s.Pressed(s.Background(theme.CardSoft)),
		s.Cursor(s.CursorPointer),
		s.Disabled(s.Cursor(s.CursorDefault)),
	)
	el.Children(func() {
		ui.Column().Style(s.Grow(1), s.Gap(2), s.MinWidth(0)).Children(func() {
			ui.Text(p.Title).Style(
				s.Font(theme.FontFamily),
				s.FontSize(14.5),
				s.FontWeight(theme.WeightActive),
				s.TextColor(theme.Ink),
			)
			if p.Description != "" {
				ui.Text(p.Description).Style(
					s.Font(theme.FontFamily),
					s.FontSize(12.5),
					s.FontWeight(theme.WeightBody),
					s.LineHeight(1.4),
					s.TextColor(theme.InkMuted),
				)
			}
		})
		ui.Box().Style(s.Width(24), s.Height(24), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true)).Children(func() {
			ui.Dynamic(func() {
				if busy() {
					ui.Spinner().Style(s.Width(17), s.Height(17), s.TextColor(theme.Accent))
					return
				}
				selected := p.Selected()
				ui.Box().
					Style(
						s.Width(22),
						s.Height(22),
						s.Radius(999),
						s.Align(s.Center),
						s.Justify(s.Center),
						s.Background(theme.Card),
						s.BorderWidth(2),
						s.BorderColor(func() style.Color {
							if selected {
								return theme.Accent
							}
							return theme.InkFaint
						}),
					).
					Children(func() {
						ui.Show(selected, func() {
							ui.Box().Style(s.Width(10), s.Height(10), s.Radius(999), s.Background(theme.Accent))
						})
					})
			})
		})
	})
	return el
}

// CheckRowProps configures a full-width checkbox row such as the noise modes
// included in the press-and-hold cycle.
type CheckRowProps struct {
	Title          string
	Description    string
	Checked        func() bool
	Pending        func() bool
	Disabled       func() bool
	DisabledReason string
	OnToggle       func()
}

// CheckRow is a checkbox list row with a circular accent check at the end.
func CheckRow(p CheckRowProps) ui.Element {
	busy := func() bool { return p.Pending != nil && p.Pending() }
	inactive := func() bool {
		return busy() || (p.Disabled != nil && p.Disabled())
	}
	el := ui.ButtonBase().
		Label(p.Title).
		Role(ui.RoleCheckBox).
		Checked(p.Checked).
		Disabled(inactive).
		FocusRingOffset(-1).
		OnClick(p.OnToggle)
	if p.DisabledReason != "" {
		el.Tooltip(func() string {
			if inactive() {
				return p.DisabledReason
			}
			return "Toggle " + p.Title
		})
	}
	el.BaseStyle(
		s.Width(s.Fill),
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Gap(12),
		s.Padding(10, 10),
		s.Radius(8),
		s.Background(s.Transparent),
		s.Hover(s.Background(theme.CardSoftHover)),
		s.Pressed(s.Background(theme.CardSoft)),
		s.Cursor(s.CursorPointer),
		s.Disabled(s.Cursor(s.CursorDefault)),
	)
	el.Children(func() {
		ui.Column().Style(s.Grow(1), s.Gap(2), s.MinWidth(0)).Children(func() {
			ui.Text(p.Title).Style(
				s.Font(theme.FontFamily),
				s.FontSize(14.5),
				s.FontWeight(theme.WeightActive),
				s.TextColor(theme.Ink),
			)
			if p.Description != "" {
				ui.Text(p.Description).Style(
					s.Font(theme.FontFamily),
					s.FontSize(12.5),
					s.FontWeight(theme.WeightBody),
					s.LineHeight(1.4),
					s.TextColor(theme.InkMuted),
				)
			}
		})
		ui.Box().Style(s.Width(24), s.Height(24), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true)).Children(func() {
			ui.Dynamic(func() {
				if busy() {
					ui.Spinner().Style(s.Width(17), s.Height(17), s.TextColor(theme.Accent))
					return
				}
				checked := p.Checked()
				ui.Box().
					Style(
						s.Width(22),
						s.Height(22),
						s.Radius(999),
						s.Align(s.Center),
						s.Justify(s.Center),
						s.Background(func() style.Color {
							if checked {
								return theme.Accent
							}
							return s.Transparent
						}),
						s.BorderWidth(func() float32 {
							if checked {
								return 0
							}
							return 2
						}),
						s.BorderColor(theme.InkFaint),
					).
					Children(func() {
						if checked {
							ui.Icon(icons.Check).Style(s.Width(13), s.Height(13), s.TextColor(theme.AccentInk))
						}
					})
			})
		})
	})
	return el
}
