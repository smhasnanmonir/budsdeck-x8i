package protocol

import "fmt"

// BatteryReading is the decoded tag-2 battery triplet: left, right and case
// percentages. Raw zero values are preserved; the UI decides how to present
// a slot that is not reporting.
type BatteryReading struct {
	Left  uint8
	Right uint8
	Case  uint8
}

// BuildBatteryQuery builds the battery read (01 08) requesting tags 1, 2, 3.
func BuildBatteryQuery() Frame {
	payload := append(MustTLV(1, nil), MustTLV(2, nil)...)
	payload = append(payload, MustTLV(3, nil)...)
	return NewFrame(OpBattery, payload)
}

// ParseBattery decodes a battery reply. Tag 2 holds left, right and case;
// tag 1 is ignored because it can be a slot value rather than a stable case
// percentage, and tag 3 holds flags. Percentages above 100 are rejected.
func ParseBattery(f Frame) (BatteryReading, error) {
	if f.Op() != OpBattery {
		return BatteryReading{}, fmt.Errorf("protocol: battery reply has op %s, want %s", OpString(f.Op()), OpString(OpBattery))
	}
	tlvs, err := DecodeTLVs(f.Payload)
	if err != nil {
		return BatteryReading{}, fmt.Errorf("battery: %w", err)
	}
	raw, ok := FindTLV(tlvs, 2)
	if !ok {
		return BatteryReading{}, fmt.Errorf("battery: reply has no tag 2: %w", ErrMalformedTLV)
	}
	if len(raw) != 3 {
		return BatteryReading{}, fmt.Errorf("battery: tag 2 must hold 3 bytes, got %d", len(raw))
	}
	r := BatteryReading{Left: raw[0], Right: raw[1], Case: raw[2]}
	for name, v := range map[string]uint8{"left": r.Left, "right": r.Right, "case": r.Case} {
		if v > 100 {
			return BatteryReading{}, fmt.Errorf("battery: %s level %d%% is out of range", name, v)
		}
	}
	return r, nil
}
