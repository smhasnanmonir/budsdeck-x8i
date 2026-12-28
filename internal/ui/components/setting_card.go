package components

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"budsdeck/internal/ui/icons"
	"budsdeck/internal/ui/theme"
)

// SettingCardProps configures one sound-mode card in Settings.
type SettingCardProps struct {
	Icon        *ui.SVG
	Title       string
	Description string
	On          func() bool
	Pending     func() bool
	Blocked     func() bool
	BlockedHint func() string
	Disabled    func() bool
	Footnote    string
	OnToggle    func(bool)
}

// SettingCard is the row card with an icon, title, description and switch.
// When blocked by a mutex it quiets its face, labels the state "Unavailable"
// as plain text and names the conflicting mode so the user knows exactly what
// to turn off first.
func SettingCard(p SettingCardProps) ui.Element {
	blocked := func() bool { return p.Blocked != nil && p.Blocked() }
	disabled := func() bool {
		return blocked() || (p.Pending != nil && p.Pending()) || (p.Disabled != nil && p.Disabled())
	}
	hint := func() string {
		if p.BlockedHint == nil {
			return ""
		}
		return p.BlockedHint()
	}

	card := ui.Column().
		Style(
			s.Width(s.Fill),
			s.Padding(14, 16),
			s.Gap(4),
			s.Radius(12),
			s.BorderWidth(1),
			s.BorderColor(theme.Line),
			s.Background(theme.Card),
		).
		Style(s.Dynamic(func() s.Attr {
			if !blocked() {
				return s.Of(s.Background(theme.Card), s.BorderColor(theme.Line))
			}
			return s.Of(s.Background(theme.CardSoft), s.BorderColor(theme.LineSoft))
		}))

	card.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Start)).Children(func() {
			ui.Box().
				Style(
					s.Width(36),
					s.Height(36),
					s.Radius(8),
					s.Align(s.Center),
					s.Justify(s.Center),
					s.NoShrink(true),
					s.Background(func() s.Color {
						if !blocked() {
							return theme.CardSoft
						}
						return theme.Card
					}),
					s.BorderWidth(1),
					s.BorderColor(theme.LineSoft),
				).
				Children(func() {
					ui.Icon(p.Icon).Style(
						s.Width(18),
						s.Height(18),
						s.TextColor(func() s.Color {
							if blocked() {
								return theme.InkFaint
							}
							if p.On() {
								return theme.Accent
							}
							return theme.InkSoft
						}),
					)
				})

			ui.Column().Style(s.Grow(1), s.Gap(3), s.MinWidth(0)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.Text(p.Title).Style(
						s.Font(theme.FontFamily),
						s.FontSize(15),
						s.FontWeight(theme.WeightTitle),
						s.LetterSpacing(-0.15),
						s.TextColor(func() s.Color {
							if !blocked() {
								return theme.Ink
							}
							return theme.InkMuted
						}),
					)
					ui.Show(func() bool { return p.Pending != nil && p.Pending() }, func() {
						ui.Spinner().Style(s.Width(13), s.Height(13), s.TextColor(theme.Accent))
					})
					ui.Show(blocked, func() {
						ui.Text("Unavailable").Style(
							s.Font(theme.FontFamily),
							s.FontSize(11.5),
							s.FontWeight(theme.WeightInput),
							s.TextColor(theme.InkMuted),
						)
					})
				})
				ui.Text(p.Description).Style(
					s.Font(theme.FontFamily),
					s.FontSize(13),
					s.FontWeight(theme.WeightBody),
					s.LineHeight(1.45),
					s.TextColor(func() s.Color {
						if !blocked() {
							return theme.InkSoft
						}
						return theme.InkMuted
					}),
				)
				ui.Row().
					Hidden(func() bool { return hint() == "" || !blocked() }).
					Style(s.Gap(6), s.Align(s.Center), s.Padding(4, 0, 0, 0)).
					Children(func() {
						ui.Icon(icons.Alert).Style(s.Width(13), s.Height(13), s.TextColor(theme.Warning))
						ui.Text(hint).Style(
							s.Font(theme.FontFamily),
							s.FontSize(12.5),
							s.FontWeight(theme.WeightInput),
							s.TextColor(theme.Warning),
						)
					})
				if p.Footnote != "" {
					ui.Text(p.Footnote).Style(
						s.Font(theme.FontFamily),
						s.FontSize(12),
						s.FontWeight(theme.WeightAccent),
						s.LineHeight(1.4),
						s.TextColor(theme.InkMuted),
					)
				}
			})

			Toggle(p.On, p.Title, disabled, func() {
				p.OnToggle(!p.On())
			})
		})
	})
	return card
}
