// Package banners renders the app's inline notice. It lives on its own so the
// connect screen and the main shell can share it without an import cycle.
package banners

import (
	"github.com/egoist/mygo/ui"

	"budsdeck/internal/app"
	"budsdeck/internal/ui/components"
)

func tone(t app.BannerTone) components.Tone {
	switch t {
	case app.ToneSuccess:
		return components.ToneSuccess
	case app.ToneWarning:
		return components.ToneWarning
	case app.ToneError:
		return components.ToneDanger
	default:
		return components.ToneAccent
	}
}

// Slot adds the banner to the current parent while a notice is set.
func Slot(a *app.App) {
	ui.Show(
		func() bool { return a.UI.Banner.Get().Title != "" },
		func() {
			ui.DynamicOnFunc(
				func() app.Banner { return a.UI.Banner.Get() },
				func(b app.Banner) {
					components.BannerView(tone(b.Tone), b.Title, b.Detail, a.DismissBanner)
				},
				func(x, y app.Banner) bool { return x == y },
			)
		},
	)
}
