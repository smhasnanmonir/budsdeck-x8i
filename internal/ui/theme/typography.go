package theme

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Text style builders implementing typography.md:
//   - single family Inter Variable with optical sizing,
//   - weights only inside 420-680,
//   - no italics,
//   - tabular numerals for changing numbers,
//   - negative tracking on headings, positive tracking on uppercase labels.

// Display is hero typography at a fixed size: weight 660, tight line height
// and negative tracking of about -0.035em.
func Display(size float32) style.Attr {
	return style.Of(
		style.Font(FontFamily),
		style.FontSize(size),
		style.FontWeight(WeightTitle),
		style.LineHeight(1.06),
		style.LetterSpacing(-0.035*size),
		style.TextColor(Ink),
	)
}

// Heading is a screen or card heading: weight 660 and -0.02em tracking.
func Heading(size float32) style.Attr {
	return style.Of(
		style.Font(FontFamily),
		style.FontSize(size),
		style.FontWeight(WeightTitle),
		style.LineHeight(1.2),
		style.LetterSpacing(-0.022*size),
		style.TextColor(Ink),
	)
}

// Title is a card title: weight 650 and -0.015em tracking.
func Title(size float32) style.Attr {
	return style.Of(
		style.Font(FontFamily),
		style.FontSize(size),
		style.FontWeight(WeightLabel),
		style.LineHeight(1.25),
		style.LetterSpacing(-0.014*size),
		style.TextColor(Ink),
	)
}

// Body is regular reading text: weight 400 or 450.
func Body(size float32) style.Attr {
	return style.Of(
		style.Font(FontFamily),
		style.FontSize(size),
		style.FontWeight(WeightBody),
		style.LineHeight(1.45),
		style.TextColor(InkSoft),
	)
}

// Label is a form/control label: weight 560 at 13-14px.
func Label(size float32) style.Attr {
	return style.Of(
		style.Font(FontFamily),
		style.FontSize(size),
		style.FontWeight(WeightButton),
		style.LineHeight(1.35),
		style.TextColor(Ink),
	)
}

// Strong is emphasized inline copy: weight 620.
func Strong(size float32) style.Attr {
	return style.Of(
		style.Font(FontFamily),
		style.FontSize(size),
		style.FontWeight(WeightStrong),
		style.LineHeight(1.35),
		style.TextColor(Ink),
	)
}

// Micro is an uppercase eyebrow/label: weight 650, 10-11.5px, +0.09em
// tracking.
func Micro(size float32) style.Attr {
	return style.Of(
		style.Font(FontFamily),
		style.FontSize(size),
		style.FontWeight(WeightLabel),
		style.LineHeight(1.2),
		style.LetterSpacing(0.095*size),
		style.TextColor(InkMuted),
	)
}

// Meta is secondary metadata: weight 500, muted.
func Meta(size float32) style.Attr {
	return style.Of(
		style.Font(FontFamily),
		style.FontSize(size),
		style.FontWeight(WeightInput),
		style.LineHeight(1.4),
		style.TextColor(InkMuted),
	)
}

// Numeric is tabular display type for percentages, counts and timers.
func Numeric(size float32, weight style.Weight) style.Attr {
	return style.Of(
		style.Font(FontFamily),
		style.FontSize(size),
		style.FontWeight(weight),
		style.LineHeight(1.05),
		style.LetterSpacing(-0.025*size),
		style.FontFeatures("tnum"),
		style.TextColor(Ink),
	)
}

// Uppercase rules: the helper above already sets tracking; these helpers
// apply the same tokens to a UI element's style.

// Weight returns style.FontWeight for a token.
func Weight(w style.Weight) style.Attr {
	return style.FontWeight(w)
}

// ensure ui import stays used if helpers below are added later.
var _ = ui.FontFamilies
