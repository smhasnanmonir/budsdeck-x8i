package protocol

import (
	"encoding/binary"
	"errors"
	"fmt"
)

const (
	startByte = 0x5A
	control   = 0x00

	// MaxPayload is the largest payload accepted for settings traffic.
	MaxPayload = 4096

	// MinFrameLen is start(1) + length(2) + control(1) + op(2) + crc(2).
	MinFrameLen = 8
	// MaxFrameLen is the largest encoded frame, header and checksum included.
	MaxFrameLen = MaxPayload + 8
)

var (
	ErrBadStart    = errors.New("protocol: frame does not start with 0x5A")
	ErrBadLength   = errors.New("protocol: invalid frame length")
	ErrBadControl  = errors.New("protocol: unsupported control byte")
	ErrBadChecksum = errors.New("protocol: CRC-16 mismatch")
	ErrTruncated   = errors.New("protocol: frame is truncated")
)

// Frame is one decoded MBB frame.
type Frame struct {
	Service byte
	Command byte
	Payload []byte
}

// NewFrame builds a frame for op with payload. The payload slice is copied.
func NewFrame(op Op, payload []byte) Frame {
	p := make([]byte, len(payload))
	copy(p, payload)
	return Frame{Service: ServiceOf(op), Command: CommandOf(op), Payload: p}
}

// Op returns the frame's operation identifier.
func (f Frame) Op() Op { return OpOf(f.Service, f.Command) }

// Encode serialises f: 5A | len(BE) | 00 | service | command | payload | crc(BE).
func Encode(f Frame) ([]byte, error) {
	if len(f.Payload) > MaxPayload {
		return nil, fmt.Errorf("%w: payload is %d bytes, maximum is %d", ErrBadLength, len(f.Payload), MaxPayload)
	}
	length := len(f.Payload) + 3
	out := make([]byte, 0, len(f.Payload)+8)
	out = append(out, startByte, byte(length>>8), byte(length), control, f.Service, f.Command)
	out = append(out, f.Payload...)
	crc := CRC16XMODEM(out)
	out = append(out, byte(crc>>8), byte(crc))
	return out, nil
}

// Decode parses exactly one complete frame. Trailing bytes are an error.
func Decode(raw []byte) (Frame, error) {
	if len(raw) < MinFrameLen {
		return Frame{}, fmt.Errorf("%w: need at least %d bytes, got %d", ErrTruncated, MinFrameLen, len(raw))
	}
	if raw[0] != startByte {
		return Frame{}, fmt.Errorf("%w: got 0x%02X", ErrBadStart, raw[0])
	}
	length := int(binary.BigEndian.Uint16(raw[1:3]))
	if length < 3 {
		return Frame{}, fmt.Errorf("%w: length field %d is below 3", ErrBadLength, length)
	}
	if length-3 > MaxPayload {
		return Frame{}, fmt.Errorf("%w: payload of %d bytes exceeds %d", ErrBadLength, length-3, MaxPayload)
	}
	total := length + 5
	if len(raw) < total {
		return Frame{}, fmt.Errorf("%w: length field wants %d bytes, got %d", ErrTruncated, total, len(raw))
	}
	if len(raw) > total {
		return Frame{}, fmt.Errorf("%w: %d trailing bytes after frame", ErrBadLength, len(raw)-total)
	}
	if raw[3] != control {
		return Frame{}, fmt.Errorf("%w: 0x%02X", ErrBadControl, raw[3])
	}
	want := binary.BigEndian.Uint16(raw[total-2:])
	if got := CRC16XMODEM(raw[:total-2]); got != want {
		return Frame{}, fmt.Errorf("%w: want 0x%04X, got 0x%04X", ErrBadChecksum, want, got)
	}
	payload := make([]byte, length-3)
	copy(payload, raw[6:total-2])
	return Frame{Service: raw[4], Command: raw[5], Payload: payload}, nil
}

// DecodeSome parses zero or more complete frames from the start of raw and
// returns the unread remainder. An incomplete trailing frame is returned in
// rest without error; any malformed byte sequence is an error.
func DecodeSome(raw []byte) (frames []Frame, rest []byte, err error) {
	buf := raw
	for len(buf) > 0 {
		if buf[0] != startByte {
			return frames, nil, fmt.Errorf("%w: got 0x%02X", ErrBadStart, buf[0])
		}
		if len(buf) < 3 {
			break
		}
		length := int(binary.BigEndian.Uint16(buf[1:3]))
		if length < 3 {
			return frames, nil, fmt.Errorf("%w: length field %d is below 3", ErrBadLength, length)
		}
		if length-3 > MaxPayload {
			return frames, nil, fmt.Errorf("%w: payload of %d bytes exceeds %d", ErrBadLength, length-3, MaxPayload)
		}
		total := length + 5
		if len(buf) < total {
			break
		}
		chunk := buf[:total]
		if chunk[3] != control {
			return frames, nil, fmt.Errorf("%w: 0x%02X", ErrBadControl, chunk[3])
		}
		want := binary.BigEndian.Uint16(chunk[total-2:])
		if got := CRC16XMODEM(chunk[:total-2]); got != want {
			return frames, nil, fmt.Errorf("%w: want 0x%04X, got 0x%04X", ErrBadChecksum, want, got)
		}
		payload := make([]byte, length-3)
		copy(payload, chunk[6:total-2])
		frames = append(frames, Frame{Service: chunk[4], Command: chunk[5], Payload: payload})
		buf = buf[total:]
	}
	rest = make([]byte, len(buf))
	copy(rest, buf)
	return frames, rest, nil
}
