package components

import (
	"github.com/egoist/mygo/ui"

	s "github.com/egoist/mygo/style"

	"budsdeck/internal/ui/theme"
)

// ButtonSize controls padding of the text buttons.
type ButtonSize int

const (
	ButtonRegular ButtonSize = iota
	ButtonSmall
)

// PrimaryAction is the accent call-to-action button.
func PrimaryAction(label string, icon *ui.SVG, onClick func()) ui.Element {
	el := ui.ButtonBase().Label(label).OnClick(onClick)
	el.BaseStyle(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Gap(7),
		s.Padding(8, 16),
		s.MinHeight(38),
		s.Radius(8),
		s.Background(theme.Accent),
		s.Hover(s.Background(theme.AccentHover)),
		s.Pressed(s.Background(theme.AccentPressed)),
		s.Cursor(s.CursorPointer),
		s.Disabled(s.Cursor(s.CursorDefault)),
	)
	el.Children(func() {
		if icon != nil {
			ui.Icon(icon).Style(s.Width(16), s.Height(16), s.TextColor(theme.AccentInk))
		}
		ui.Text(label).Style(
			s.Font(theme.FontFamily),
			s.FontSize(13),
			s.FontWeight(theme.WeightButton),
			s.TextColor(theme.AccentInk),
			s.NoWrap(true),
		)
	})
	return el
}

// SecondaryAction is the neutral outlined button.
func SecondaryAction(label string, icon *ui.SVG, onClick func()) ui.Element {
	return secondaryAction(label, icon, onClick, false)
}

// SecondaryActionCompact is the smaller outlined button for dense rows such as
// the two actions in the Settings device card.
func SecondaryActionCompact(label string, icon *ui.SVG, onClick func()) ui.Element {
	return secondaryAction(label, icon, onClick, true)
}

func secondaryAction(label string, icon *ui.SVG, onClick func(), compact bool) ui.Element {
	gap, padX, padY, minH, fontSize, iconSize := float32(7), float32(14), float32(8), float32(36), float32(13), float32(16)
	if compact {
		gap, padX, padY, minH, fontSize, iconSize = 6, 10, 7, 34, 12.5, 15
	}
	el := ui.ButtonBase().Label(label).OnClick(onClick)
	el.BaseStyle(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Gap(gap),
		s.Padding(padY, padX),
		s.MinHeight(minH),
		s.Radius(8),
		s.Background(theme.Card),
		s.BorderWidth(1),
		s.BorderColor(theme.Line),
		s.Hover(s.Background(theme.CardSoftHover)),
		s.Pressed(s.Background(theme.CardSoft)),
		s.Cursor(s.CursorPointer),
		s.Disabled(s.Cursor(s.CursorDefault)),
	)
	el.Children(func() {
		if icon != nil {
			ui.Icon(icon).Style(s.Width(iconSize), s.Height(iconSize), s.TextColor(theme.InkSoft))
		}
		ui.Text(label).Style(
			s.Font(theme.FontFamily),
			s.FontSize(fontSize),
			s.FontWeight(theme.WeightButton),
			s.TextColor(theme.Ink),
			s.NoWrap(true),
		)
	})
	return el
}

// DangerAction is an outlined button for stopping an active action, such as
// stopping a ringing earbud.
func DangerAction(label string, icon *ui.SVG, onClick func()) ui.Element {
	el := ui.ButtonBase().Label(label).OnClick(onClick)
	el.BaseStyle(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Gap(7),
		s.Padding(8, 14),
		s.MinHeight(36),
		s.Radius(8),
		s.Background(theme.DangerSoft),
		s.BorderWidth(1),
		s.BorderColor(theme.Danger),
		s.Hover(s.Background(theme.DangerSoft)),
		s.Pressed(s.Background(theme.CardSoft)),
		s.Cursor(s.CursorPointer),
		s.Disabled(s.Cursor(s.CursorDefault)),
	)
	el.Children(func() {
		if icon != nil {
			ui.Icon(icon).Style(s.Width(15), s.Height(15), s.TextColor(theme.Danger))
		}
		ui.Text(label).Style(
			s.Font(theme.FontFamily),
			s.FontSize(13),
			s.FontWeight(theme.WeightButton),
			s.TextColor(theme.Danger),
			s.NoWrap(true),
		)
	})
	return el
}

// TextLink is a quiet inline action such as "Open Settings".
func TextLink(label string, icon *ui.SVG, onClick func()) ui.Element {
	el := ui.ButtonBase().Label(label).OnClick(onClick)
	el.BaseStyle(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Gap(4),
		s.Padding(4, 6),
		s.Radius(6),
		s.Background(s.Transparent),
		s.Hover(s.Background(theme.AccentSoft)),
		s.Cursor(s.CursorPointer),
	)
	el.Children(func() {
		ui.Text(label).Style(
			s.Font(theme.FontFamily),
			s.FontSize(12.5),
			s.FontWeight(theme.WeightButton),
			s.TextColor(theme.Accent),
			s.NoWrap(true),
		)
		if icon != nil {
			ui.Icon(icon).Style(s.Width(13), s.Height(13), s.TextColor(theme.Accent))
		}
	})
	return el
}

// IconAction is a square icon-only button with an accessible label and tip.
type IconActionProps struct {
	Icon     *ui.SVG
	Label    string
	Tooltip  string
	OnClick  func()
	Disabled func() bool
	// Flat drops the card face for toolbars on colored surfaces.
	Flat bool
}

// IconAction renders a compact icon-only button.
func IconAction(p IconActionProps) ui.Element {
	el := ui.ButtonBase().Label(p.Label).Tooltip(p.Tooltip).OnClick(p.OnClick)
	base := s.Of(
		s.Width(34), s.Height(34), s.Radius(8),
		s.Align(s.Center), s.Justify(s.Center),
		s.Background(theme.Card), s.BorderWidth(1), s.BorderColor(theme.Line),
		s.Hover(s.Background(theme.CardSoftHover)),
		s.Pressed(s.Background(theme.CardSoft)),
		s.Cursor(s.CursorPointer),
		s.Disabled(s.Cursor(s.CursorDefault)),
	)
	if p.Flat {
		base = s.Of(
			s.Width(32), s.Height(32), s.Radius(7),
			s.Align(s.Center), s.Justify(s.Center),
			s.Background(s.Transparent),
			s.Hover(s.Background(theme.CardSoftHover)),
			s.Pressed(s.Background(theme.CardSoft)),
			s.Cursor(s.CursorPointer),
			s.Disabled(s.Cursor(s.CursorDefault)),
		)
	}
	el.BaseStyle(base)
	if p.Disabled != nil {
		el.Disabled(p.Disabled)
	}
	el.Children(func() {
		ui.Icon(p.Icon).Style(s.Width(17), s.Height(17), s.TextColor(theme.InkSoft))
	})
	return el
}
