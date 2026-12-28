package profile

import (
	"errors"
	"testing"

	"budsdeck/internal/protocol"
)

func TestLooksLikeX8i(t *testing.T) {
	yes := []string{"HONOR CHOICE Earbuds X8i", "honor choice earbuds x8i", "VLN-ME00", "vln me00", "  X8i  "}
	for _, name := range yes {
		if !LooksLikeX8i(name) {
			t.Errorf("LooksLikeX8i(%q) = false, want true", name)
		}
	}
	no := []string{"", "HONOR CHOICE Earbuds X5s", "Galaxy Buds3 Pro", "WH-1000XM5", "HONOR MagicWatch"}
	for _, name := range no {
		if LooksLikeX8i(name) {
			t.Errorf("LooksLikeX8i(%q) = true, want false", name)
		}
	}
}

func TestAddressLabel(t *testing.T) {
	if got := AddressLabel("12:34:56:78:9A:BC"); got != "12:34:••:••:9A:BC" {
		t.Errorf("AddressLabel = %q", got)
	}
	if got := AddressLabel("123456789ABC"); got != "12:34:••:••:9A:BC" {
		t.Errorf("AddressLabel compact = %q", got)
	}
	if got := AddressLabel("not-an-address"); got != "not-an-address" {
		t.Errorf("AddressLabel garbage = %q", got)
	}
}

func TestNoiseValidation(t *testing.T) {
	for _, mode := range NoiseModes {
		for _, level := range ANCLevels {
			if err := ValidateNoise(mode, level); err != nil {
				t.Errorf("ValidateNoise(%v, %v) = %v", mode, level, err)
			}
		}
	}
	if err := ValidateNoise(NoiseMode(3), LevelUltra); err == nil {
		t.Error("mode 3 accepted")
	}
	if err := ValidateNoise(NoiseCancelling, ANCLevel(4)); err == nil {
		t.Error("level 4 accepted")
	}
	if len(NoiseModes) != 3 || NoiseModes[0] != NoiseCancelling || NoiseModes[1] != NoiseOff || NoiseModes[2] != NoiseAwareness {
		t.Errorf("NoiseModes order = %v", NoiseModes)
	}
}

func TestSwitchPropertiesAndMutex(t *testing.T) {
	wantProps := map[SwitchID]protocol.PropertyID{
		SwitchSpatial:     {Service: 4, Property: 0},
		SwitchDynamicBass: {Service: 4, Property: 1},
		SwitchGameMode:    {Service: 4, Property: 2},
		SwitchAdaptiveANC: {Service: 4, Property: 3},
	}
	for id, want := range wantProps {
		if got := id.Property(); got != want {
			t.Errorf("%s property = %v, want %v", id.Name(), got, want)
		}
	}
	if (SwitchID(9)).Valid() {
		t.Error("switch 9 should be invalid")
	}

	adaptiveOn := SwitchStates{AdaptiveANC: true}
	for _, id := range []SwitchID{SwitchSpatial, SwitchDynamicBass} {
		err := ValidateSwitchChange(adaptiveOn, id, true)
		var ce *ConflictError
		if !errors.As(err, &ce) {
			t.Errorf("turning on %s with Adaptive ANC on: err = %v, want ConflictError", id.Name(), err)
		}
		if ce != nil && len(ce.Blockers) != 1 {
			t.Errorf("%s blockers = %v, want one", id.Name(), ce.Blockers)
		}
		if got := adaptiveOn.ActiveConflicts(id); len(got) != 1 || got[0] != SwitchAdaptiveANC {
			t.Errorf("%s active conflicts = %v", id.Name(), got)
		}
	}
	// Game mode combines with everything.
	if err := ValidateSwitchChange(adaptiveOn, SwitchGameMode, true); err != nil {
		t.Errorf("game mode with adaptive on: %v", err)
	}
	if err := ValidateSwitchChange(SwitchStates{}, SwitchSpatial, true); err != nil {
		t.Errorf("spatial with nothing on: %v", err)
	}
	// Turning something off is always allowed.
	if err := ValidateSwitchChange(adaptiveOn, SwitchAdaptiveANC, false); err != nil {
		t.Errorf("turning adaptive off: %v", err)
	}
	// Spatial and dynamic bass block each other as well.
	sb := SwitchStates{Spatial: true}
	if sb.CanTurnOn(SwitchDynamicBass) {
		t.Error("dynamic bass should be blocked while spatial is on")
	}
	if sb.With(SwitchDynamicBass, true).ActiveConflicts(SwitchAdaptiveANC)[0] != SwitchSpatial {
		t.Error("active conflicts should report spatial first")
	}
	if _, err := ParseSwitchValue(2); err == nil {
		t.Error("switch value 2 accepted")
	}
	if on, err := ParseSwitchValue(1); err != nil || !on {
		t.Errorf("ParseSwitchValue(1) = %v, %v", on, err)
	}
	if SwitchValue(true) != 1 || SwitchValue(false) != 0 {
		t.Error("SwitchValue mapping wrong")
	}
}

func TestGesturePropertiesAndOptions(t *testing.T) {
	wantProps := map[GestureSetting]protocol.PropertyID{
		GestureTap2Left:  {Service: 5, Property: 2},
		GestureTap2Right: {Service: 5, Property: 3},
		GestureTap3Left:  {Service: 5, Property: 5},
		GestureTap3Right: {Service: 5, Property: 6},
		GestureHold:      {Service: 6, Property: 1},
	}
	for g, want := range wantProps {
		if got := g.Property(); got != want {
			t.Errorf("%s property = %v, want %v", g.Name(), got, want)
		}
	}
	// Values observed live on the X8i must all be valid options.
	observed := GestureStates{Tap2Left: 1, Tap2Right: 1, Tap3Left: 1, Tap3Right: 0, Hold: 0}
	for _, g := range AllGestures {
		if err := ValidateGesture(g, observed.Value(g)); err != nil {
			t.Errorf("observed %s value %d rejected: %v", g.Name(), observed.Value(g), err)
		}
	}
	if got := observed.With(GestureTap2Right, 3).Tap2Right; got != 3 {
		t.Errorf("With tap2 right = %d, want 3", got)
	}
	// Option ranges differ by setting: 3 is Previous for tap-twice but invalid for tap-three.
	if !GestureTap2Left.OptionValid(Tap2Previous) {
		t.Error("tap-twice should allow 3 (previous)")
	}
	if GestureTap3Left.OptionValid(3) {
		t.Error("tap-three must reject 3")
	}
	if GestureHold.OptionValid(2) {
		t.Error("hold must reject 2")
	}
	if err := ValidateGesture(GestureSetting(9), 0); err == nil {
		t.Error("unknown gesture accepted")
	}
	if err := ValidateGesture(GestureHold, Tap2PlayPause); err != nil {
		t.Fatalf("hold value 1 must be valid: %v", err)
	}
}

func TestHoldCycleMapping(t *testing.T) {
	cases := []struct {
		value uint8
		bits  HoldModes
	}{
		{1, HoldANC | HoldOff},
		{2, HoldANC | HoldOff | HoldAwareness},
		{3, HoldANC | HoldAwareness},
		{4, HoldOff | HoldAwareness},
	}
	for _, tc := range cases {
		v, ok := HoldCycleValue(tc.bits)
		if !ok || v != tc.value {
			t.Errorf("HoldCycleValue(%b) = %d, %v; want %d", tc.bits, v, ok, tc.value)
		}
		bits, ok := HoldModesFromValue(tc.value)
		if !ok || bits != tc.bits {
			t.Errorf("HoldModesFromValue(%d) = %b, %v; want %b", tc.value, bits, ok, tc.bits)
		}
		if !tc.bits.Valid() || tc.bits.Count() < 2 {
			t.Errorf("bits %b should be valid with >=2 modes", tc.bits)
		}
	}
	for _, bad := range []uint8{0, 5, 6, 7, 255} {
		if _, ok := HoldModesFromValue(bad); ok {
			t.Errorf("value %d should not map", bad)
		}
	}
	for _, badBits := range []HoldModes{0, HoldANC, HoldOff, HoldAwareness, HoldAll | 8} {
		if _, ok := HoldCycleValue(badBits); ok {
			t.Errorf("bits %b should be invalid", badBits)
		}
		if err := ValidateHoldCycle(badBits); err == nil {
			t.Errorf("ValidateHoldCycle(%b) should fail", badBits)
		}
	}
	// Round robin: from all three, unchecking one yields each valid pair.
	for _, mode := range HoldModeList {
		next, err := HoldAll.Toggle(mode)
		if err != nil {
			t.Fatalf("Toggle(%v) from all: %v", mode, err)
		}
		if next.Count() != 2 || !next.Valid() {
			t.Errorf("Toggle(%v) from all = %b, invalid", mode, next)
		}
		// Re-checking it returns to all three.
		back, err := next.Toggle(mode)
		if err != nil || back != HoldAll {
			t.Errorf("Toggle(%v) back = %b, %v", mode, back, err)
		}
		// Unchecking one of the two remaining modes would leave one mode: refused.
		other := HoldModeList[0]
		if other == mode {
			other = HoldModeList[1]
		}
		if _, err := next.Toggle(other); !errors.Is(err, ErrMinHoldModes) {
			t.Errorf("Toggle(%v) from pair %b = err %v, want ErrMinHoldModes", other, next, err)
		}
		if next.CanToggle(other) {
			t.Errorf("CanToggle(%v) from pair %b = true, want false", other, next)
		}
	}
	if _, err := HoldAll.Toggle(0); err == nil {
		t.Error("toggling unknown mode 0 should fail")
	}
}

func TestPropertyBatches(t *testing.T) {
	seen := map[protocol.PropertyID]bool{}
	for _, batch := range PropertyBatches {
		if len(batch) == 0 || len(batch) > protocol.MaxPropertyBatch {
			t.Errorf("batch size %d out of range", len(batch))
		}
		for _, id := range batch {
			if seen[id] {
				t.Errorf("duplicate property %s across batches", id)
			}
			seen[id] = true
		}
	}
	if len(seen) != len(AllSwitches)+len(AllGestures) {
		t.Errorf("batches hold %d properties, want %d", len(seen), len(AllSwitches)+len(AllGestures))
	}
}
