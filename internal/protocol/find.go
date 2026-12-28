package protocol

import "fmt"

// Find sides on the wire.
const (
	SideLeft  = 1
	SideRight = 2
)

// FindReading reports which earbuds are currently ringing.
type FindReading struct {
	Left  bool
	Right bool
}

// BuildFindStateQuery builds the find-state read (2B 76) for tags 1 and 2.
func BuildFindStateQuery() Frame {
	payload := append(MustTLV(1, nil), MustTLV(2, nil)...)
	return NewFrame(OpFindState, payload)
}

// ParseFindState decodes a 2B 76 reply: tag 1 is left, tag 2 is right, each
// a single 0 or 1 byte.
func ParseFindState(f Frame) (FindReading, error) {
	if f.Op() != OpFindState {
		return FindReading{}, fmt.Errorf("protocol: find state reply has op %s, want %s", OpString(f.Op()), OpString(OpFindState))
	}
	tlvs, err := DecodeTLVs(f.Payload)
	if err != nil {
		return FindReading{}, fmt.Errorf("find state: %w", err)
	}
	left, err := findFlag(tlvs, 1, "left")
	if err != nil {
		return FindReading{}, err
	}
	right, err := findFlag(tlvs, 2, "right")
	if err != nil {
		return FindReading{}, err
	}
	return FindReading{Left: left, Right: right}, nil
}

func findFlag(tlvs []TLV, tag byte, name string) (bool, error) {
	raw, ok := FindTLV(tlvs, tag)
	if !ok {
		return false, fmt.Errorf("find state: reply has no tag %d (%s): %w", tag, name, ErrMalformedTLV)
	}
	if len(raw) != 1 {
		return false, fmt.Errorf("find state: tag %d (%s) must hold 1 byte, got %d", tag, name, len(raw))
	}
	switch raw[0] {
	case 0:
		return false, nil
	case 1:
		return true, nil
	default:
		return false, fmt.Errorf("find state: tag %d (%s) value %d is not 0 or 1", tag, name, raw[0])
	}
}

// BuildFindWrite builds the find command (2B 73): tag 1 side (1 left, 2
// right), tag 2 ring (1 start, 0 stop).
func BuildFindWrite(side uint8, ring bool) (Frame, error) {
	if side != SideLeft && side != SideRight {
		return Frame{}, fmt.Errorf("protocol: find side %d is invalid (want 1 left or 2 right)", side)
	}
	state := byte(0)
	if ring {
		state = 1
	}
	payload := append(MustTLV(1, []byte{side}), MustTLV(2, []byte{state})...)
	return NewFrame(OpFindWrite, payload), nil
}
