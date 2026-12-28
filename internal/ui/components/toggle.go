package components

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"budsdeck/internal/ui/theme"
)

// Toggle is the BudsDeck switch. It is a ButtonBase with role switch so
// keyboard, focus ring, disabled state and assistive technology all work; the
// track and knob are regular elements with bound styles, so no custom draw is
// needed.
func Toggle(on func() bool, label string, disabled func() bool, onToggle func()) ui.Element {
	el := ui.ButtonBase().
		Label(label).
		Role(ui.RoleSwitch).
		Checked(on).
		OnClick(onToggle).
		FocusRingOffset(3).
		BaseStyle(
			s.Width(44),
			s.Height(24),
			s.Padding(0),
			s.Radius(999),
			s.Background(s.Transparent),
			s.BorderWidth(0),
			s.Cursor(s.CursorPointer),
			s.Disabled(s.Cursor(s.CursorDefault)),
		)
	if disabled != nil {
		el.Disabled(disabled)
	}
	el.Children(func() {
		ui.Row().
			Style(
				s.Width(s.Fill),
				s.Height(s.Fill),
				s.Padding(3),
				s.Radius(999),
				s.Align(s.Center),
				s.Background(func() s.Color {
					if on() {
						return theme.Accent
					}
					return theme.ToggleOff
				}),
				s.Dynamic(func() s.Attr {
					if on() {
						return s.Justify(s.End)
					}
					return s.Justify(s.Start)
				}),
			).
			Children(func() {
				ui.Box().Style(
					s.Width(18),
					s.Height(18),
					s.Radius(999),
					s.Background(theme.ToggleKnob),
					s.Shadow(s.BoxShadow{Y: 1, Blur: 2, Color: theme.ShadowLift}),
				)
			})
	})
	return el
}
