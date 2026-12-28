// Package icons embeds and parses BudsDeck's original line-icon set. Every
// icon is a 24x24 SVG drawn with currentColor so ui.Icon can tint it.
package icons

import (
	"embed"
	"fmt"
	"io/fs"
	"strings"

	"github.com/egoist/mygo/ui"
)

//go:embed assets/*.svg
var assets embed.FS

// parsed is initialized before the package-level icon variables below, which
// look their SVGs up in it.
var parsed = loadAssets()

func loadAssets() map[string]*ui.SVG {
	out := map[string]*ui.SVG{}
	entries, err := fs.ReadDir(assets, "assets")
	if err != nil {
		panic(fmt.Sprintf("icons: read assets: %v", err))
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".svg") {
			continue
		}
		data, err := assets.ReadFile("assets/" + e.Name())
		if err != nil {
			panic(fmt.Sprintf("icons: read %s: %v", e.Name(), err))
		}
		svg, err := ui.ParseSVG(data)
		if err != nil {
			panic(fmt.Sprintf("icons: parse %s: %v", e.Name(), err))
		}
		out[strings.TrimSuffix(e.Name(), ".svg")] = svg
	}
	return out
}

func get(name string) *ui.SVG {
	svg, ok := parsed[name]
	if !ok {
		panic("icons: missing icon " + name)
	}
	return svg
}

// Icons used across the app.
var (
	Home         = get("home")
	Find         = get("find")
	Shortcuts    = get("shortcuts")
	Settings     = get("settings")
	Bluetooth    = get("bluetooth")
	NoiseANC     = get("noise-anc")
	NoiseOff     = get("noise-off")
	NoiseAware   = get("noise-awareness")
	Spatial      = get("spatial")
	SpatialOff   = get("spatial-off")
	Bass         = get("bass")
	Game         = get("game")
	Adaptive     = get("adaptive")
	Dual         = get("dual")
	Case         = get("case")
	Earbud       = get("earbud")
	Refresh      = get("refresh")
	ChevronRight = get("chevron-right")
	ChevronDown  = get("chevron-down")
	Check        = get("check")
	Close        = get("close")
	Info         = get("info")
	Alert        = get("alert")
	Lock         = get("lock")
	Sparkles     = get("sparkles")
	Ring         = get("ring")
	Stop         = get("stop")
	Phone        = get("phone")
	Pointer      = get("pointer")
	Hold         = get("hold")
	ArrowRight   = get("arrow-right")
	ArrowLeft    = get("arrow-left")
	Switch       = get("switch")
	Wave         = get("wave")
)

// Names returns every embedded icon name, sorted.
func Names() []string {
	names := make([]string, 0, len(parsed))
	for name := range parsed {
		names = append(names, name)
	}
	// Deterministic order for contact sheets and tests.
	for i := 0; i < len(names); i++ {
		for j := i + 1; j < len(names); j++ {
			if names[j] < names[i] {
				names[i], names[j] = names[j], names[i]
			}
		}
	}
	return names
}

// ByName returns the parsed SVG for a contact sheet or tests.
func ByName(name string) *ui.SVG { return parsed[name] }
