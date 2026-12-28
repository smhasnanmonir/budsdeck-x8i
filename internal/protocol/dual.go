package protocol

import "fmt"

// BuildDualQuery builds the dual-connection read (2B 2E).
func BuildDualQuery() Frame {
	return NewFrame(OpDualRead, MustTLV(1, nil))
}

// ParseDual decodes a 2B 2E reply: tag 1 is a single 0 or 1 byte.
func ParseDual(f Frame) (bool, error) {
	if f.Op() != OpDualRead {
		return false, fmt.Errorf("protocol: dual connection reply has op %s, want %s", OpString(f.Op()), OpString(OpDualRead))
	}
	tlvs, err := DecodeTLVs(f.Payload)
	if err != nil {
		return false, fmt.Errorf("dual connection: %w", err)
	}
	raw, ok := FindTLV(tlvs, 1)
	if !ok {
		return false, fmt.Errorf("dual connection: reply has no tag 1: %w", ErrMalformedTLV)
	}
	if len(raw) != 1 {
		return false, fmt.Errorf("dual connection: tag 1 must hold 1 byte, got %d", len(raw))
	}
	switch raw[0] {
	case 0:
		return false, nil
	case 1:
		return true, nil
	default:
		return false, fmt.Errorf("dual connection: value %d is not 0 or 1", raw[0])
	}
}

// BuildDualWrite builds the dual-connection write (2B 2F).
func BuildDualWrite(on bool) Frame {
	v := byte(0)
	if on {
		v = 1
	}
	return NewFrame(OpDualWrite, MustTLV(1, []byte{v}))
}
