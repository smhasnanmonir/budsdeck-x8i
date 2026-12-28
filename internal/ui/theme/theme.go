package theme

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Install applies the BudsDeck light and dark themes to a window, following
// the system appearance.
func Install(c *ui.Context) {
	c.SetThemes(Light(), Dark())
}

// Light returns a fresh copy of the BudsDeck light theme.
func Light() *ui.Theme {
	t := *ui.LightTheme()
	t.Font = FontFamily
	t.FontSize = 15
	t.Background = style.Hex("#EEF2F8")
	t.Surface = style.Hex("#FFFFFF")
	t.SurfaceHover = style.Hex("#F1F4FA")
	t.SurfacePressed = style.Hex("#E8EDF6")
	t.Border = style.Hex("#E2E8F1")
	t.BorderStrong = style.Hex("#C3CEDF")
	t.Text = style.Hex("#0D1526")
	t.TextMuted = style.Hex("#6B768B")
	t.Accent = style.Hex("#2E5FE8")
	t.AccentHover = style.Hex("#2553D4")
	t.AccentPressed = style.Hex("#1E45B9")
	t.AccentText = style.Hex("#FFFFFF")
	t.Focus = style.Hex("#2E5FE8")
	t.FocusRingWidth = 2
	t.FocusRingOffset = 2
	t.Selection = style.Hex("#CFDEFD")
	t.Danger = style.Hex("#D14343")
	t.Warning = style.Hex("#B27416")
	t.Success = style.Hex("#0F9468")
	t.Inverse = style.Hex("#0E1627")
	t.InverseText = style.Hex("#F5F8FE")
	t.Scrollbar = style.Hex("#C4CEDD")
	t.ScrollbarWidth = 8
	t.Radius = 12
	t.Spacing = 4
	t.DisabledOpacity = 0.56
	return &t
}

// Dark returns a fresh copy of the BudsDeck dark theme.
func Dark() *ui.Theme {
	t := *ui.DarkTheme()
	t.Font = FontFamily
	t.FontSize = 15
	t.Background = style.Hex("#090E18")
	t.Surface = style.Hex("#121B2B")
	t.SurfaceHover = style.Hex("#1B273B")
	t.SurfacePressed = style.Hex("#23314A")
	t.Border = style.Hex("#243149")
	t.BorderStrong = style.Hex("#3B4A66")
	t.Text = style.Hex("#F2F6FD")
	t.TextMuted = style.Hex("#8794AB")
	t.Accent = style.Hex("#6F96FF")
	t.AccentHover = style.Hex("#8AABFF")
	t.AccentPressed = style.Hex("#5B84F6")
	t.AccentText = style.Hex("#071021")
	t.Focus = style.Hex("#8AABFF")
	t.FocusRingWidth = 2
	t.FocusRingOffset = 2
	t.Selection = style.Hex("#28447F")
	t.Danger = style.Hex("#FF8383")
	t.Warning = style.Hex("#F3BD5C")
	t.Success = style.Hex("#4AD3A0")
	t.Inverse = style.Hex("#F2F6FD")
	t.InverseText = style.Hex("#0C1322")
	t.Scrollbar = style.Hex("#3A4863")
	t.ScrollbarWidth = 8
	t.Radius = 12
	t.Spacing = 4
	t.DisabledOpacity = 0.5
	return &t
}
