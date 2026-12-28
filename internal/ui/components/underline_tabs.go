package components

import (
	"github.com/egoist/mygo/style"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"budsdeck/internal/ui/theme"
)

// UnderlineTabs is the reference-style text tab row with an accent underline.
// It is built on ui.TabsBase so arrow keys, Home/End and screen readers work.
func UnderlineTabs(selected *ui.Signal[int], labels []string) ui.Element {
	tabs := ui.TabsBase(selected)
	tabs.List.
		Style(
			s.Direction(s.Horizontal),
			s.Align(s.Center),
			s.Gap(30),
			s.BorderWidth(0, 0, 1, 0),
			s.BorderColor(theme.Line),
		).
		Children(func() {
			for i, name := range labels {
				index := i
				tabs.Tab().
					Label(name).
					Style(
						s.Padding(4, 2, 10, 2),
						s.Radius(0),
						s.Background(s.Transparent),
						s.BorderWidth(0, 0, 2, 0),
						s.BorderColor(s.Transparent),
						s.Cursor(s.CursorPointer),
						s.Checked(s.BorderColor(theme.Accent)),
						s.Hover(s.Background(s.Transparent)),
					).
					Children(func() {
						ui.Text(name).Style(
							s.Font(theme.FontFamily),
							s.FontSize(15),
							s.LineHeight(1.3),
							s.FontWeight(func() style.Weight {
								if selected.Get() == index {
									return style.Weight(theme.WeightActive)
								}
								return style.Weight(theme.WeightButton)
							}),
							s.TextColor(func() style.Color {
								if selected.Get() == index {
									return theme.Accent
								}
								return theme.InkMuted
							}),
							s.NoWrap(true),
						)
					})
			}
		})
	return tabs.List
}
