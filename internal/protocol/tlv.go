package protocol

import (
	"encoding/binary"
	"errors"
	"fmt"
)

const (
	// TagResult carries the result code of a write or an error frame.
	TagResult = 0x7F
	// MaxTLVLen is the largest length the two-byte TLV length encoding holds.
	MaxTLVLen = 0x3FFF
)

var (
	ErrMalformedTLV = errors.New("protocol: malformed TLV")
)

// TLV is one tag-length-value entry. Tag has its high bit masked off.
type TLV struct {
	Tag   byte
	Value []byte
}

// EncodeTLV appends tag, length and value to dst. tag must fit in seven bits.
func EncodeTLV(dst []byte, tag byte, value []byte) ([]byte, error) {
	if tag&0x80 != 0 {
		return nil, fmt.Errorf("%w: tag 0x%02X has the high bit set", ErrMalformedTLV, tag)
	}
	if len(value) > MaxTLVLen {
		return nil, fmt.Errorf("%w: value of %d bytes is too long", ErrMalformedTLV, len(value))
	}
	dst = append(dst, tag)
	if len(value) < 0x80 {
		dst = append(dst, byte(len(value)))
	} else {
		dst = append(dst, 0x80|byte(len(value)>>7), byte(len(value)&0x7F))
	}
	return append(dst, value...), nil
}

// MustTLV is EncodeTLV for values built from code-controlled data. It panics
// if the tag or length cannot be encoded; callers validate user-facing values
// before calling it.
func MustTLV(tag byte, value []byte) []byte {
	out, err := EncodeTLV(nil, tag, value)
	if err != nil {
		panic(err)
	}
	return out
}

// EncodeTLVs encodes several entries back to back.
func EncodeTLVs(tlvs []TLV) ([]byte, error) {
	var out []byte
	for _, t := range tlvs {
		var err error
		out, err = EncodeTLV(out, t.Tag, t.Value)
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}

// DecodeTLVs parses a payload that consists only of TLVs. Lengths of 128 or
// more must use the two-byte form; a short value encoded with the two-byte
// form is rejected to keep encodings canonical.
func DecodeTLVs(data []byte) ([]TLV, error) {
	var out []TLV
	for i := 0; i < len(data); {
		tag := data[i] & 0x7F
		i++
		if i >= len(data) {
			return nil, fmt.Errorf("%w: missing length for tag %d", ErrMalformedTLV, tag)
		}
		l := int(data[i])
		i++
		if l&0x80 != 0 {
			if i >= len(data) {
				return nil, fmt.Errorf("%w: truncated two-byte length for tag %d", ErrMalformedTLV, tag)
			}
			hi := l & 0x7F
			l = hi<<7 | int(data[i])
			i++
			if l < 0x80 {
				return nil, fmt.Errorf("%w: non-canonical two-byte length %d for tag %d", ErrMalformedTLV, l, tag)
			}
		}
		if l > len(data)-i {
			return nil, fmt.Errorf("%w: tag %d wants %d bytes, %d remaining", ErrMalformedTLV, tag, l, len(data)-i)
		}
		value := make([]byte, l)
		copy(value, data[i:i+l])
		i += l
		out = append(out, TLV{Tag: tag, Value: value})
	}
	return out, nil
}

// FindTLV returns the first entry with tag.
func FindTLV(tlvs []TLV, tag byte) ([]byte, bool) {
	for _, t := range tlvs {
		if t.Tag == tag {
			return t.Value, true
		}
	}
	return nil, false
}

// U32 encodes a big-endian unsigned 32-bit value.
func U32(v uint32) []byte {
	b := make([]byte, 4)
	binary.BigEndian.PutUint32(b, v)
	return b
}

// ReadU32 decodes a big-endian unsigned 32-bit value, requiring exactly four bytes.
func ReadU32(b []byte) (uint32, error) {
	if len(b) != 4 {
		return 0, fmt.Errorf("%w: expected 4 bytes for uint32, got %d", ErrMalformedTLV, len(b))
	}
	return binary.BigEndian.Uint32(b), nil
}

// SingleByte returns the TLV's value when it holds exactly one byte.
func SingleByte(t TLV) (byte, error) {
	if len(t.Value) != 1 {
		return 0, fmt.Errorf("%w: tag %d must hold 1 byte, got %d", ErrMalformedTLV, t.Tag, len(t.Value))
	}
	return t.Value[0], nil
}
