package protocol

import "fmt"

// Hold-cycle values used by 2B 18 / 2B 19: 1 ANC+Off, 2 all three,
// 3 ANC+Awareness, 4 Off+Awareness. Single-mode cycles do not exist in the
// protocol, so anything outside 1..4 is rejected.
const (
	HoldCycleMin = 1
	HoldCycleMax = 4
)

// HoldCycleValue is a validated hold-cycle selector.
type HoldCycleValue uint8

// Valid reports whether v is a hold-cycle value the earbuds accept.
func (v HoldCycleValue) Valid() bool { return v >= HoldCycleMin && v <= HoldCycleMax }

// BuildHoldCycleQuery builds the hold-cycle read (2B 19) for tags 1 and 2.
func BuildHoldCycleQuery() Frame {
	payload := append(MustTLV(1, nil), MustTLV(2, nil)...)
	return NewFrame(OpHoldCycleRead, payload)
}

// ParseHoldCycle decodes a 2B 19 reply. Both tags carry the same cycle value;
// a mismatch is treated as malformed so a half-applied write never looks
// confirmed.
func ParseHoldCycle(f Frame) (HoldCycleValue, error) {
	if f.Op() != OpHoldCycleRead {
		return 0, fmt.Errorf("protocol: hold cycle reply has op %s, want %s", OpString(f.Op()), OpString(OpHoldCycleRead))
	}
	tlvs, err := DecodeTLVs(f.Payload)
	if err != nil {
		return 0, fmt.Errorf("hold cycle: %w", err)
	}
	first, err := holdByte(tlvs, 1)
	if err != nil {
		return 0, err
	}
	second, err := holdByte(tlvs, 2)
	if err != nil {
		return 0, err
	}
	if first != second {
		return 0, fmt.Errorf("hold cycle: tag 1 is %d but tag 2 is %d", first, second)
	}
	return HoldCycleValue(first), nil
}

func holdByte(tlvs []TLV, tag byte) (uint8, error) {
	raw, ok := FindTLV(tlvs, tag)
	if !ok {
		return 0, fmt.Errorf("hold cycle: reply has no tag %d: %w", tag, ErrMalformedTLV)
	}
	if len(raw) != 1 {
		return 0, fmt.Errorf("hold cycle: tag %d must hold 1 byte, got %d", tag, len(raw))
	}
	v := HoldCycleValue(raw[0])
	if !v.Valid() {
		return 0, fmt.Errorf("hold cycle: value %d is out of range %d..%d", raw[0], HoldCycleMin, HoldCycleMax)
	}
	return raw[0], nil
}

// BuildHoldCycleWrite builds the hold-cycle write (2B 18), carrying the same
// value in tags 1 and 2.
func BuildHoldCycleWrite(v HoldCycleValue) (Frame, error) {
	if !v.Valid() {
		return Frame{}, fmt.Errorf("protocol: hold cycle %d is out of range %d..%d", v, HoldCycleMin, HoldCycleMax)
	}
	payload := append(MustTLV(1, []byte{byte(v)}), MustTLV(2, []byte{byte(v)})...)
	return NewFrame(OpHoldCycleWrite, payload), nil
}
