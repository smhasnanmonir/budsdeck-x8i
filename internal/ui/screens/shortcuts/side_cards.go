package shortcuts

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"budsdeck/internal/app"
	"budsdeck/internal/content"
	"budsdeck/internal/ui/art"
	"budsdeck/internal/ui/theme"
)

// artCard shows the shortcut bud with a soft pulsing touch ripple. The static
// SVG holds the blue touch orb; the Draw callback adds slow rings around it.
// A plain caption under the artwork explains the gesture; there is no badge.
func artCard(a *app.App, tab int) ui.Element {
	tabSignal := a.UI.ShortcutTab
	caption := content.ShortcutsTapArtCaption
	if tab == 1 {
		caption = content.ShortcutsHoldArtCaption
	}
	return ui.Column().
		Style(
			s.Width(s.Fill), s.Padding(14, 16, 16, 16), s.Gap(4), s.Align(s.Center),
			s.Background(theme.Card), s.Radius(12), s.BorderWidth(1), s.BorderColor(theme.Line),
		).
		Children(func() {
			ui.Box().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
				artBox := ui.Box().
					// Center the 196x249 artwork inside the 212x236 box so the
					// art is balanced and the drawn ripple rings stay on the orb.
					Style(s.Width(212), s.Height(236), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).
					Draw(func(p *ui.Painter, r ui.Rect) {
						// Touch orb center: the image overhangs the box by 6.5 px
						// top and bottom and sits 8 px in from the left, so the
						// orb at (118, 100) of the 220x280 artwork lands at
						// (113.1, 82.4) inside the 212x236 box.
						cx := r.X + r.W*0.5336
						cy := r.Y + r.H*0.3492
						wave := s.RGBA(46, 95, 232, 1)
						if p.Theme().Dark {
							wave = s.RGBA(125, 160, 255, 1)
						}
						if p.ReduceMotion() {
							return
						}
						p.AnimationFrameRate(24)
						phase := float32(float64(p.Now().UnixMilli()%3200) / 3200)
						for i := range 2 {
							t := phase + float32(i)*0.5
							if t >= 1 {
								t -= 1
							}
							var ring ui.Path
							ring.Circle(cx, cy, 30+t*58)
							p.StrokePath(&ring, 2.5, wave.Alpha((1-t)*0.28))
						}
					})
				ui.Effect(func() {
					_ = tabSignal.Get()
					artBox.Repaint()
				})
				artBox.Children(func() {
					ui.Image(art.ShortcutBud).Style(s.Width(196), s.Height(249))
				})
			})
			ui.Text(caption).Style(
				s.Font(theme.FontFamily), s.FontSize(12.5), s.FontWeight(theme.WeightInput),
				s.TextColor(theme.InkSoft), s.TextAlign(s.Center), s.MaxWidth(252),
			)
		})
}

// callCard shows the fixed call-related shortcut as read-only information:
// a plain text block, with "Fixed by firmware" as quiet metadata rather than
// a badge.
func callCard(tab int) ui.Element {
	when := content.ShortcutsTapCallWhen
	what := content.ShortcutsTapCallWhat
	if tab == 1 {
		when = content.ShortcutsHoldCallWhen
		what = content.ShortcutsHoldCallWhat
	}
	return ui.Column().
		Style(
			s.Width(s.Fill), s.Padding(14, 16), s.Gap(4), s.Radius(12),
			s.Background(theme.Card), s.BorderWidth(1), s.BorderColor(theme.Line),
		).
		Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Text(content.ShortcutsDuringCall).Style(theme.Micro(10), s.Grow(1))
				ui.Text(content.ShortcutsFixedBadge).Style(
					s.Font(theme.FontFamily), s.FontSize(11.5), s.FontWeight(theme.WeightInput), s.TextColor(theme.InkMuted),
				)
			})
			ui.Text(when).Style(s.Font(theme.FontFamily), s.FontSize(12.5), s.FontWeight(theme.WeightInput), s.TextColor(theme.InkMuted))
			ui.Text(what).Style(
				s.Font(theme.FontFamily), s.FontSize(15.5), s.FontWeight(theme.WeightTitle),
				s.LineHeight(1.25), s.LetterSpacing(-0.2), s.TextColor(theme.Ink),
			)
			ui.Text(content.ShortcutsCallNote).Style(
				s.Font(theme.FontFamily), s.FontSize(12), s.FontWeight(theme.WeightBody), s.LineHeight(1.45), s.TextColor(theme.InkSoft),
			)
		})
}

// tipCard lists three short tips for the active tab. It sits under the
// gesture lists in the wide column so every line stays on one row and the
// illustration column never needs scrolling at the default window size.
func tipCard(tab int) ui.Element {
	tips := []string{content.ShortcutsTapTip1, content.ShortcutsTapTip2, content.ShortcutsTapTip3}
	if tab == 1 {
		tips = []string{content.ShortcutsHoldTip1, content.ShortcutsHoldTip2, content.ShortcutsHoldTip3}
	}
	return ui.Column().
		Style(
			s.Width(s.Fill), s.Padding(10, 14), s.Gap(5), s.Radius(10),
			s.Background(theme.CardSoft), s.BorderWidth(1), s.BorderColor(theme.LineSoft),
		).
		Children(func() {
			ui.Text(content.ShortcutsTapTipTitle).Style(
				s.Font(theme.FontFamily), s.FontSize(12.5), s.FontWeight(theme.WeightStrong), s.TextColor(theme.InkSoft),
			)
			for _, tip := range tips {
				ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Start)).Children(func() {
					ui.Box().Style(s.Width(4), s.Height(4), s.Radius(999), s.Background(theme.InkFaint), s.Margin(7, 0, 0, 0), s.NoShrink(true))
					ui.Text(tip).Style(s.Grow(1), s.Font(theme.FontFamily), s.FontSize(12.5), s.FontWeight(theme.WeightBody), s.LineHeight(1.45), s.TextColor(theme.InkSoft))
				})
			}
		})
}
