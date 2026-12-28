package protocol

import "fmt"

// ResultOK is the success code carried in a tag-7F result TLV.
const ResultOK = 100000

// ResultUnsupported is the error code returned for commands the device does
// not implement (for example EQ reads and the legacy game/hold commands on X8i).
const ResultUnsupported = 100003

// ParseResult looks for a tag-7F result TLV in f and decodes it as a uint32.
// ok is false when the frame carries no result TLV.
func ParseResult(f Frame) (code uint32, ok bool, err error) {
	tlvs, derr := DecodeTLVs(f.Payload)
	if derr != nil {
		return 0, false, derr
	}
	raw, found := FindTLV(tlvs, TagResult)
	if !found {
		return 0, false, nil
	}
	code, err = ReadU32(raw)
	if err != nil {
		return 0, false, fmt.Errorf("result tag: %w", err)
	}
	return code, true, nil
}

// Rejection is an explicit error reply from the earbuds.
type Rejection struct {
	Op   Op
	Code uint32
}

func (e *Rejection) Error() string {
	switch e.Code {
	case ResultUnsupported:
		return fmt.Sprintf("earbuds do not support command %s (code %d)", OpString(e.Op), e.Code)
	default:
		return fmt.Sprintf("earbuds rejected command %s with code %d", OpString(e.Op), e.Code)
	}
}

// IsRejection reports whether the frame is an error reply for its op.
//
// On X8i a failure frame carries a tag-7F result TLV with code 100003 (or
// another failure code). A tag-7F TLV is NOT by itself an error marker:
//   - 01 39 property writes answer with a lone tag-7F TLV holding 100000,
//   - 2B 73 find writes answer with the echoed side in tag 1 followed by
//     tag 7F holding 0, and the ring starts anyway.
//
// So codes 100000 (OK) and 0 (acknowledgement) are treated as success, and any
// other code as a rejection.
func IsRejection(f Frame) (*Rejection, bool, error) {
	code, ok, err := ParseResult(f)
	if err != nil || !ok {
		return nil, false, err
	}
	if code == ResultOK || code == 0 {
		return nil, false, nil
	}
	return &Rejection{Op: f.Op(), Code: code}, true, nil
}
