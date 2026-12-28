package theme

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestThemeTokensFollowTypographySpec(t *testing.T) {
	light, dark := Light(), Dark()
	if light.Dark || !dark.Dark {
		t.Fatalf("Dark flags wrong: light.Dark=%v dark.Dark=%v", light.Dark, dark.Dark)
	}
	if light.Font != FontFamily || dark.Font != FontFamily {
		t.Fatalf("theme font = %q / %q, want %q", light.Font, dark.Font, FontFamily)
	}
	if light.FontSize != 15 || dark.FontSize != 15 {
		t.Errorf("base font size = %v / %v, want 15", light.FontSize, dark.FontSize)
	}
	if WeightBody != 400 {
		t.Errorf("plain body weight = %v, want 400", WeightBody)
	}
	// Every explicit weight token stays inside the typography.md range 420-680.
	weights := map[string]style.Weight{
		"WeightAccent": WeightAccent, "WeightInput": WeightInput, "WeightRow": WeightRow,
		"WeightButton": WeightButton, "WeightActive": WeightActive, "WeightStrong": WeightStrong,
		"WeightLabel": WeightLabel, "WeightTitle": WeightTitle, "WeightPill": WeightPill,
	}
	for name, w := range weights {
		if w < 420 || w > 680 {
			t.Errorf("%s = %v is outside the 420-680 range", name, w)
		}
	}
	if WeightPill != 680 || WeightLabel != 650 || WeightTitle != 660 || WeightButton != 560 {
		t.Errorf("core weight tokens drifted from typography.md")
	}
	// The handoff uses one family only; both themes must resolve text to it.
	if light.Background == dark.Background {
		t.Error("light and dark backgrounds should differ")
	}
}

func TestInterVariableIsRegistered(t *testing.T) {
	families := ui.FontFamilies()
	for _, f := range families {
		if f.Name == FontFamily {
			if !f.Registered {
				t.Fatalf("%s is a system font, not our embedded font", FontFamily)
			}
			return
		}
	}
	t.Fatalf("%s is not registered among %d families", FontFamily, len(families))
}
