// Package find is the Find earbuds screen: two animated earbud panels with
// independent ring/stop buttons confirmed by the earbuds.
package find

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"budsdeck/internal/app"
	"budsdeck/internal/content"
	"budsdeck/internal/earbuds"
	"budsdeck/internal/ui/art"
	"budsdeck/internal/ui/components"
	"budsdeck/internal/ui/icons"
	"budsdeck/internal/ui/theme"
)

// Screen renders Find earbuds.
func Screen(a *app.App) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(18)).Children(func() {
		mainCard(a)
		components.InfoNote(icons.Info, content.FindInfoTitle, content.FindInfoBody, components.ToneAccent)
	})
}

func mainCard(a *app.App) ui.Element {
	both := func() bool {
		f := a.UI.State.Get().Find
		return f.Left && f.Right
	}
	return components.Card(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Stretch)).Children(func() {
			ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() { earPanel(a, earbuds.SideLeft) })
			ui.Box().Style(s.Width(1), s.Background(theme.LineSoft), s.AlignSelf(s.Stretch), s.Margin(8, 0, 8, 0))
			ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() { earPanel(a, earbuds.SideRight) })
		})
		// One fixed-height status line under the panels: a calm caption while
		// idle, swapped in place for the both-ringing notice. Keeping the slot
		// in the layout means the card never resizes or jumps when the second
		// earbud starts ringing.
		ui.Box().Style(s.Width(s.Fill), s.Height(34), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Dynamic(func() {
				if both() {
					ui.Row().Style(s.Gap(7), s.Align(s.Center)).Children(func() {
						ui.Icon(icons.Wave).Style(s.Width(14), s.Height(14), s.TextColor(theme.Accent))
						ui.Text(content.FindBothNote).Style(s.Font(theme.FontFamily), s.FontSize(12.5), s.FontWeight(theme.WeightActive), s.TextColor(theme.Accent))
					})
					return
				}
				ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
					ui.Icon(icons.Info).Style(s.Width(14), s.Height(14), s.TextColor(theme.InkFaint))
					ui.Text(content.FindIllustrationNote).Style(s.Font(theme.FontFamily), s.FontSize(12.5), s.FontWeight(theme.WeightBody), s.TextColor(theme.InkMuted))
				})
			})
		})
	})
}

func earPanel(a *app.App, side earbuds.Side) {
	isLeft := side == earbuds.SideLeft
	ringingGet := func() bool {
		f := a.UI.State.Get().Find
		if isLeft {
			return f.Left
		}
		return f.Right
	}
	ringingPeek := func() bool {
		f := a.UI.State.Peek().Find
		if isLeft {
			return f.Left
		}
		return f.Right
	}
	pendingGet := func() bool { return a.UI.Pending.Get()[app.RingPendingKey(side)] }
	offline := func() bool { return a.UI.Phase.Get() != app.PhaseConnected }

	ui.Column().Style(s.Width(s.Fill), s.Padding(6, 6, 10, 6), s.Gap(8), s.Align(s.Center)).Children(func() {
		// Illustration with animated pulse rings behind it.
		// Center the artwork horizontally so the head sits on the pulse rings'
		// center: ring center (0.48, 0.37) of the box matches the head at
		// (94, 104) of the 200x280 artwork at 168x235.
		artBox := ui.Box().
			Style(s.Width(252), s.Height(236), s.NoShrink(true), s.Align(s.Center)).
			Draw(func(p *ui.Painter, r ui.Rect) {
				cx := r.X + r.W*0.48
				cy := r.Y + r.H*0.37
				wave := s.RGBA(46, 95, 232, 1)
				if p.Theme().Dark {
					wave = s.RGBA(125, 160, 255, 1)
				}
				if !ringingPeek() || p.ReduceMotion() {
					alpha := float32(0.10)
					if ringingPeek() {
						alpha = 0.26
					}
					for i, radius := range []float32{72, 98} {
						var ring ui.Path
						ring.Circle(cx, cy, radius)
						p.StrokePath(&ring, 2.5, wave.Alpha(alpha-float32(i)*0.04))
					}
					return
				}
				// Cap the ripple at a radius that stays inside the card: the
				// orb sits only ~87 px below the top padding, so a wider ring
				// would spill over the card's top edge.
				p.AnimationFrameRate(30)
				ms := float64(p.Now().UnixMilli()%1500) / 1500
				for i := range 3 {
					t := float32(ms) + float32(i)/3
					if t >= 1 {
						t -= 1
					}
					radius := 60 + t*48
					var ring ui.Path
					ring.Circle(cx, cy, radius)
					p.StrokePath(&ring, 3, wave.Alpha((1-t)*0.42))
				}
				var core ui.Path
				core.Circle(cx, cy, 46)
				p.StrokePath(&core, 2, wave.Alpha(0.22))
			})
		ui.Effect(func() {
			_ = ringingGet()
			artBox.Repaint()
		})
		// Both artworks share the 200x280 viewBox aspect ratio, so the earbuds
		// are never stretched and the pulse rings stay concentric with the head.
		artBox.Children(func() {
			if isLeft {
				ui.Image(art.BudLeft).Style(s.Width(168), s.Height(235))
			} else {
				ui.Image(art.BudRight).Style(s.Width(168), s.Height(235))
			}
		})

		// L / R badge, lit in the accent while this earbud is ringing.
		ui.Box().
			Style(
				s.Width(28), s.Height(28), s.Radius(8), s.Align(s.Center), s.Justify(s.Center),
				s.Background(func() s.Color {
					if ringingGet() {
						return theme.Accent
					}
					return theme.CardSoft
				}),
				s.BorderWidth(1),
				s.BorderColor(func() s.Color {
					if ringingGet() {
						return theme.Accent
					}
					return theme.Line
				}),
			).
			Children(func() {
				letter := "L"
				if !isLeft {
					letter = "R"
				}
				ui.Text(letter).Style(
					s.Font(theme.FontFamily), s.FontSize(12.5), s.FontWeight(theme.WeightTitle),
					s.TextColor(func() s.Color {
						if ringingGet() {
							return theme.AccentInk
						}
						return theme.InkSoft
					}),
				)
			})

		ui.Column().Style(s.Gap(3), s.Align(s.Center)).Children(func() {
			ui.Text(content.SideLabel(side)).Style(theme.Title(16))
			ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
				ui.Dynamic(func() {
					if ringingGet() {
						components.StatusDot(components.ToneAccent)
						ui.Text(content.FindRinging).Style(s.Font(theme.FontFamily), s.FontSize(12.5), s.FontWeight(theme.WeightActive), s.TextColor(theme.Accent))
						return
					}
					components.StatusDot(components.ToneNeutral)
					ui.Text(content.FindIdle).Style(s.Font(theme.FontFamily), s.FontSize(12.5), s.FontWeight(theme.WeightInput), s.TextColor(theme.InkMuted))
				})
			})
		})

		// Fixed action slot: Ring, Stop and the pending row all use the same
		// 176x44 box so the button never shifts sideways or changes height
		// when the state changes.
		ui.Box().Style(s.Padding(6, 0, 0, 0), s.Height(50), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Dynamic(func() {
				if pendingGet() {
					label := content.FindStarting
					if ringingGet() {
						label = content.FindStopping
					}
					ui.Row().
						Style(s.Width(176), s.MinHeight(44), s.Padding(11, 20), s.Gap(9), s.Align(s.Center), s.Justify(s.Center), s.Radius(13), s.Background(theme.CardSoft), s.BorderWidth(1), s.BorderColor(theme.Line)).
						Children(func() {
							ui.Spinner().Style(s.Width(15), s.Height(15), s.TextColor(theme.Accent))
							ui.Text(label).Style(s.Font(theme.FontFamily), s.FontSize(13.5), s.FontWeight(theme.WeightButton), s.TextColor(theme.InkSoft), s.NoWrap(true))
						})
					return
				}
				if ringingGet() {
					btn := components.DangerAction(content.FindStop, icons.Stop, func() { a.Ring(side, false) })
					btn.Label(content.StopRingingLabel(content.SideLabel(side)))
					btn.Style(s.Width(176), s.MinHeight(44), s.Padding(11, 20))
					btn.Disabled(offline)
					return
				}
				title := content.FindRingLeft
				if !isLeft {
					title = content.FindRingRight
				}
				btn := components.PrimaryAction(title, icons.Ring, func() { a.Ring(side, true) })
				btn.Style(s.Width(176), s.MinHeight(44), s.Padding(11, 20))
				btn.Disabled(offline)
			})
		})
	})
}
