package profile

import "budsdeck/internal/protocol"

// Property addresses on the X8i, kept here so screens and tests refer to
// names rather than magic numbers.
var (
	PropSpatial     = SwitchSpatial.Property()
	PropDynamicBass = SwitchDynamicBass.Property()
	PropGameMode    = SwitchGameMode.Property()
	PropAdaptiveANC = SwitchAdaptiveANC.Property()

	PropTap2Left  = GestureTap2Left.Property()
	PropTap2Right = GestureTap2Right.Property()
	PropTap3Left  = GestureTap3Left.Property()
	PropTap3Right = GestureTap3Right.Property()
	PropHold      = GestureHold.Property()
)

// SwitchReadBatch is the single property read that refreshes all four
// switches (4.0-4.3). It stays inside the seven-property batch limit.
var SwitchReadBatch = []protocol.PropertyID{PropSpatial, PropDynamicBass, PropGameMode, PropAdaptiveANC}

// GestureReadBatch is the single property read that refreshes all five
// shortcuts (5.2, 5.3, 5.5, 5.6, 6.1).
var GestureReadBatch = []protocol.PropertyID{PropTap2Left, PropTap2Right, PropTap3Left, PropTap3Right, PropHold}

// PropertyBatches lists every property read the app needs, each at or below
// protocol.MaxPropertyBatch.
var PropertyBatches = [][]protocol.PropertyID{SwitchReadBatch, GestureReadBatch}
