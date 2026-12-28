package components

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"budsdeck/internal/content"
	"budsdeck/internal/ui/icons"
	"budsdeck/internal/ui/theme"
)

// Tone is a semantic color family for status dots and notices.
type Tone int

const (
	ToneNeutral Tone = iota
	ToneAccent
	ToneSuccess
	ToneWarning
	ToneDanger
)

// ToneColors returns foreground, soft background and border colors for tone.
func ToneColors(tone Tone) (fg, bg, border s.Color) {
	switch tone {
	case ToneAccent:
		return theme.Accent, theme.AccentSoft, theme.AccentLine
	case ToneSuccess:
		return theme.Success, theme.SuccessSoft, theme.Success
	case ToneWarning:
		return theme.Warning, theme.WarningSoft, theme.Warning
	case ToneDanger:
		return theme.Danger, theme.DangerSoft, theme.Danger
	default:
		return theme.InkSoft, theme.CardSoft, theme.Line
	}
}

// StatusDot is the small state dot beside a status label.
func StatusDot(tone Tone) ui.Element {
	fg, _, _ := ToneColors(tone)
	return ui.Box().Style(s.Width(7), s.Height(7), s.Radius(999), s.Background(fg), s.NoShrink(true))
}

// StatusInline is a dot and a plain status label. It deliberately has no
// container: status reads as metadata, not as a badge.
func StatusInline(tone Tone, label string, busy bool) ui.Element {
	fg, _, _ := ToneColors(tone)
	return ui.Row().Style(s.Gap(7), s.Align(s.Center), s.NoShrink(true)).Children(func() {
		if busy {
			ui.Spinner().Style(s.Width(12), s.Height(12), s.TextColor(fg))
		} else {
			StatusDot(tone)
		}
		ui.Text(label).Style(
			s.Font(theme.FontFamily),
			s.FontSize(12.5),
			s.FontWeight(theme.WeightActive),
			s.TextColor(theme.Ink),
			s.NoWrap(true),
		)
	})
}

// BannerView is the inline notice shown under a page header.
func BannerView(tone Tone, title, detail string, onDismiss func()) ui.Element {
	fg, bg, border := ToneColors(tone)
	icon := icons.Info
	switch tone {
	case ToneSuccess:
		icon = icons.Check
	case ToneWarning, ToneDanger:
		icon = icons.Alert
	}
	return ui.Row().
		Style(
			s.Width(s.Fill),
			s.Padding(11, 14),
			s.Gap(10),
			s.Align(s.Start),
			s.Radius(10),
			s.Background(bg),
			s.BorderWidth(1),
			s.BorderColor(border),
		).
		Children(func() {
			ui.Icon(icon).Style(s.Width(16), s.Height(16), s.TextColor(fg), s.Margin(1, 0, 0, 0), s.NoShrink(true))
			ui.Column().Style(s.Grow(1), s.Gap(2), s.MinWidth(0)).Children(func() {
				ui.Text(title).Style(s.Font(theme.FontFamily), s.FontSize(13), s.FontWeight(theme.WeightStrong), s.TextColor(theme.Ink))
				if detail != "" {
					ui.Text(detail).Style(s.Font(theme.FontFamily), s.FontSize(12.5), s.FontWeight(theme.WeightBody), s.LineHeight(1.42), s.TextColor(theme.InkSoft))
				}
			})
			ui.ButtonBase().
				Label(content.BannerDismissLabel).
				Tooltip(content.BannerDismiss).
				Style(s.Width(26), s.Height(26), s.Radius(6), s.Background(s.Transparent), s.Cursor(s.CursorPointer), s.Hover(s.Background(theme.Card)), s.Align(s.Center), s.Justify(s.Center)).
				OnClick(onDismiss).
				Children(func() {
					ui.Icon(icons.Close).Style(s.Width(14), s.Height(14), s.TextColor(theme.InkSoft))
				})
		})
}
