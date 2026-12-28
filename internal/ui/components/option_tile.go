package components

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"budsdeck/internal/ui/theme"
)

// OptionTileProps configures a selectable noise-control tile.
type OptionTileProps struct {
	Icon     *ui.SVG
	Title    string
	Hint     string
	Label    string
	Selected func() bool
	Pending  func() bool
	Disabled func() bool
	OnSelect func()
}

// OptionTile is a radio-style card with a plain icon, a title and a short
// hint, used for the noise modes on Home.
func OptionTile(p OptionTileProps) ui.Element {
	label := p.Label
	if label == "" {
		label = p.Title
	}
	el := ui.ButtonBase().
		Label(label).
		Role(ui.RoleRadio).
		Checked(p.Selected).
		FocusRingOffset(1).
		OnClick(func() {
			if p.Pending != nil && p.Pending() {
				return
			}
			p.OnSelect()
		})
	if p.Disabled != nil {
		el.Disabled(p.Disabled)
	}

	el.BaseStyle(
		s.Width(s.Fill),
		s.Direction(s.Vertical),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Gap(8),
		s.Padding(14, 16),
		s.MinHeight(118),
		s.Radius(12),
		s.BorderWidth(1),
		s.Background(theme.CardSoft),
		s.BorderColor(s.Transparent),
		s.Cursor(s.CursorPointer),
		s.Disabled(s.Cursor(s.CursorDefault)),
	)
	el.Style(s.Dynamic(func() s.Attr {
		if p.Selected() {
			return s.Of(
				s.Background(theme.AccentSoft),
				s.BorderColor(theme.AccentLine),
				s.Hover(s.BorderColor(theme.Accent)),
			)
		}
		return s.Of(
			s.Background(theme.CardSoft),
			s.BorderColor(s.Transparent),
			s.Hover(s.Background(theme.CardSoftHover)),
			s.Pressed(s.Background(theme.CardSoft)),
		)
	}))

	el.Children(func() {
		ui.Box().Style(s.Width(24), s.Height(24), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Dynamic(func() {
				if p.Pending != nil && p.Pending() {
					ui.Spinner().Style(s.Width(18), s.Height(18), s.TextColor(theme.Accent))
					return
				}
				ui.Icon(p.Icon).Style(
					s.Width(22),
					s.Height(22),
					s.TextColor(func() s.Color {
						if p.Selected() {
							return theme.Accent
						}
						return theme.InkSoft
					}),
				)
			})
		})

		ui.Column().Style(s.Gap(2), s.Align(s.Center)).Children(func() {
			ui.Text(p.Title).Style(
				s.Font(theme.FontFamily),
				s.FontSize(14),
				s.FontWeight(func() s.Weight {
					if p.Selected() {
						return s.Weight(theme.WeightActive)
					}
					return s.Weight(theme.WeightButton)
				}),
				s.TextColor(func() s.Color {
					if p.Selected() {
						return theme.Accent
					}
					return theme.Ink
				}),
				s.NoWrap(true),
			)
			if p.Hint != "" {
				// Reserve two lines for every hint so icons, titles and hints
				// line up across the row even when only one hint wraps.
				ui.Text(p.Hint).Style(
					s.Font(theme.FontFamily),
					s.FontSize(12),
					s.FontWeight(theme.WeightAccent),
					s.LineHeight(1.35),
					s.MinHeight(33),
					s.TextAlign(s.Center),
					s.TextColor(func() s.Color {
						if p.Selected() {
							return theme.InkSoft
						}
						return theme.InkMuted
					}),
					s.MaxLines(2),
				)
			}
		})
	})
	return el
}

// SegmentOption is one choice of a Segmented control.
type SegmentOption struct {
	Label       string
	AccessLabel string
	Selected    func() bool
	Disabled    func() bool
	OnSelect    func()
}

// Segmented is a bordered row of mutually exclusive options, used for ANC
// depth and the Spatial audio On/Off choice.
func Segmented(options []SegmentOption) ui.Element {
	row := ui.Row().
		Style(
			s.Background(theme.CardSoft),
			s.BorderWidth(1),
			s.BorderColor(theme.Line),
			s.Radius(9),
			s.Padding(3),
			s.Gap(2),
			s.Align(s.Center),
			s.NoShrink(true),
		)
	row.Children(func() {
		for _, opt := range options {
			o := opt
			label := o.AccessLabel
			if label == "" {
				label = o.Label
			}
			btn := ui.ButtonBase().
				Label(label).
				Role(ui.RoleRadio).
				Checked(o.Selected).
				FocusRingOffset(2).
				OnClick(func() { o.OnSelect() })
			if o.Disabled != nil {
				btn.Disabled(o.Disabled)
			}
			btn.BaseStyle(
				s.Direction(s.Horizontal),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.Padding(5, 12),
				s.MinHeight(30),
				s.Radius(6),
				s.BorderWidth(1),
				s.BorderColor(s.Transparent),
				s.Background(s.Transparent),
				s.Cursor(s.CursorPointer),
				s.Disabled(s.Cursor(s.CursorDefault)),
			)
			btn.Style(s.Dynamic(func() s.Attr {
				if o.Selected() {
					return s.Of(
						s.Background(theme.AccentSoft),
						s.BorderColor(theme.AccentLine),
						s.Hover(s.BorderColor(theme.Accent)),
					)
				}
				return s.Of(s.Hover(s.Background(theme.CardSoftHover)))
			}))
			btn.Children(func() {
				ui.Text(o.Label).Style(
					s.Font(theme.FontFamily),
					s.FontSize(12.5),
					s.FontWeight(func() s.Weight {
						if o.Selected() {
							return s.Weight(theme.WeightActive)
						}
						return s.Weight(theme.WeightInput)
					}),
					s.TextColor(func() s.Color {
						if o.Selected() {
							return theme.Accent
						}
						return theme.InkSoft
					}),
					s.NoWrap(true),
				)
			})
		}
	})
	return row
}
