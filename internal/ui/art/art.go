// Package art embeds BudsDeck's original SVG illustrations: the earbuds hero,
// the Find illustrations, the shortcut artwork, the brand mark and the app icon.
package art

import (
	"embed"
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
)

//go:embed assets/*.svg
var assets embed.FS

var parsed = loadAssets()

func loadAssets() map[string]*ui.SVG {
	out := map[string]*ui.SVG{}
	entries, err := assets.ReadDir("assets")
	if err != nil {
		panic(fmt.Sprintf("art: read assets: %v", err))
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".svg") {
			continue
		}
		data, err := assets.ReadFile("assets/" + e.Name())
		if err != nil {
			panic(fmt.Sprintf("art: read %s: %v", e.Name(), err))
		}
		svg, err := ui.ParseSVG(data)
		if err != nil {
			panic(fmt.Sprintf("art: parse %s: %v", e.Name(), err))
		}
		out[strings.TrimSuffix(e.Name(), ".svg")] = svg
	}
	return out
}

// Name returns the parsed asset by file name without extension.
func Name(name string) *ui.SVG {
	svg, ok := parsed[name]
	if !ok {
		panic("art: missing asset " + name)
	}
	return svg
}

// Design assets.
var (
	Logo        = Name("logo-mark")
	AppIcon     = Name("app-icon")
	HeroBuds    = Name("hero-buds")
	BudLeft     = Name("bud-left")
	BudRight    = Name("bud-right")
	ShortcutBud = Name("shortcut-bud")
)

// Names lists every embedded illustration.
func Names() []string {
	out := make([]string, 0, len(parsed))
	for name := range parsed {
		out = append(out, name)
	}
	return out
}
