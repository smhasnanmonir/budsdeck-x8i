// Package theme is the BudsDeck design system: the embedded Inter Variable
// font, weight and size tokens from typography.md, and the light and dark
// palettes applied to every window.
package theme

import (
	_ "embed"
	"fmt"

	"github.com/egoist/mygo/ui"
)

//go:embed fonts/InterVariable.ttf
var interVariable []byte

// FontFamily is the single family every piece of text uses.
const FontFamily = "Inter Variable"

func init() {
	if err := ui.RegisterFont(interVariable, FontFamily); err != nil {
		panic(fmt.Sprintf("theme: register %s: %v", FontFamily, err))
	}
}
