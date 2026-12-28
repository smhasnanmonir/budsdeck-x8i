package theme

import (
	"github.com/egoist/mygo/style"
)

// Weight tokens stay inside the typography.md range 420-680; 700+ is never
// used. 560 is the standard control weight, 650 the uppercase label weight
// and 660 the heading weight.
const (
	WeightBody   style.Weight = 400
	WeightAccent style.Weight = 480
	WeightInput  style.Weight = 500
	WeightRow    style.Weight = 520
	WeightButton style.Weight = 560
	WeightActive style.Weight = 600
	WeightStrong style.Weight = 620
	WeightLabel  style.Weight = 650
	WeightTitle  style.Weight = 660
	WeightPill   style.Weight = 680
)

// Palette tokens. Every color is an adaptive LightDark pair so the whole app
// follows the window theme without rebuilding views.
var (
	// Surfaces
	Canvas        = style.LightDark(style.Hex("#EEF2F8"), style.Hex("#090E18"))
	Sidebar       = style.LightDark(style.Hex("#F8FAFD"), style.Hex("#0D1421"))
	Card          = style.LightDark(style.Hex("#FFFFFF"), style.Hex("#121B2B"))
	CardSoft      = style.LightDark(style.Hex("#F5F7FB"), style.Hex("#172133"))
	CardSoftHover = style.LightDark(style.Hex("#ECF1F8"), style.Hex("#1E2B42"))
	CardInset     = style.LightDark(style.Hex("#FAFBFD"), style.Hex("#0F1725"))
	Line          = style.LightDark(style.Hex("#E4E9F2"), style.Hex("#243149"))
	LineSoft      = style.LightDark(style.Hex("#EEF1F7"), style.Hex("#1B2639"))

	// Text
	Ink      = style.LightDark(style.Hex("#0D1526"), style.Hex("#F2F6FD"))
	InkSoft  = style.LightDark(style.Hex("#4E5A6F"), style.Hex("#AAB6CB"))
	InkMuted = style.LightDark(style.Hex("#7C879C"), style.Hex("#7D8AA1"))
	InkFaint = style.LightDark(style.Hex("#A6B0C2"), style.Hex("#5B6880"))

	// Accent (the blue from the reference screens)
	Accent        = style.LightDark(style.Hex("#2E5FE8"), style.Hex("#6F96FF"))
	AccentHover   = style.LightDark(style.Hex("#2553D4"), style.Hex("#8AABFF"))
	AccentPressed = style.LightDark(style.Hex("#1E45B9"), style.Hex("#5B84F6"))
	AccentInk     = style.LightDark(style.Hex("#FFFFFF"), style.Hex("#081020"))
	AccentSoft    = style.LightDark(style.Hex("#EAF0FF"), style.Hex("#1A2B52"))
	AccentSoftHov = style.LightDark(style.Hex("#DFE8FF"), style.Hex("#223665"))
	AccentLine    = style.LightDark(style.Hex("#C3D3FF"), style.Hex("#3E5DA8"))

	// Status
	Success     = style.LightDark(style.Hex("#0F9468"), style.Hex("#4AD3A0"))
	SuccessSoft = style.LightDark(style.Hex("#E3F6EE"), style.Hex("#112E25"))
	Warning     = style.LightDark(style.Hex("#B27416"), style.Hex("#F3BD5C"))
	WarningSoft = style.LightDark(style.Hex("#FFF3DE"), style.Hex("#33260F"))
	Danger      = style.LightDark(style.Hex("#D14343"), style.Hex("#FF8383"))
	DangerSoft  = style.LightDark(style.Hex("#FDECEC"), style.Hex("#3A1C20"))

	// Controls
	ToggleOff  = style.LightDark(style.Hex("#DDE4EF"), style.Hex("#2B3A55"))
	ToggleKnob = style.LightDark(style.Hex("#FFFFFF"), style.Hex("#F7FAFF"))
	Scrim      = style.LightDark(style.RGBA(13, 21, 38, 0.06), style.RGBA(0, 0, 0, 0.25))

	// Fixed colors for content on colored surfaces
	OnAccent      = style.Hex("#FFFFFF")
	OnAccentMuted = style.Hex("#C9D8FF")

	// Decorative
	HeroTintA   = style.LightDark(style.Hex("#DDE8FF"), style.Hex("#18284B"))
	HeroTintB   = style.LightDark(style.Hex("#FFEFE2"), style.Hex("#31221A"))
	HeroTintC   = style.LightDark(style.Hex("#E6F6F4"), style.Hex("#12302F"))
	ShadowTint  = style.LightDark(style.RGBA(22, 40, 84, 0.08), style.RGBA(0, 0, 0, 0.45))
	ShadowLift  = style.LightDark(style.RGBA(22, 40, 84, 0.12), style.RGBA(0, 0, 0, 0.55))
	OverlayTint = style.LightDark(style.RGBA(238, 242, 248, 0.86), style.RGBA(9, 14, 24, 0.86))

	// Tier badges
	TierAmber      = style.LightDark(style.Hex("#B8720F"), style.Hex("#F3BD5C"))
	TierAmberSoft  = style.LightDark(style.Hex("#FFF2DC"), style.Hex("#35270E"))
	TierViolet     = style.LightDark(style.Hex("#6D46D9"), style.Hex("#B49BFF"))
	TierVioletSoft = style.LightDark(style.Hex("#F0EAFF"), style.Hex("#271F45"))

	// Wave rings used by Find and Shortcuts illustrations
	Wave = style.LightDark(style.Hex("#2E5FE8"), style.Hex("#7DA0FF"))
)
