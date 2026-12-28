package protocol

import (
	"bytes"
	"encoding/hex"
	"errors"
	"strings"
	"testing"
)

func mustHex(t *testing.T, s string) []byte {
	t.Helper()
	b, err := hex.DecodeString(strings.NewReplacer(" ", "", "\n", "", "\t", "").Replace(s))
	if err != nil {
		t.Fatalf("bad hex %q: %v", s, err)
	}
	return b
}

func mustEncode(t *testing.T, f Frame) []byte {
	t.Helper()
	out, err := Encode(f)
	if err != nil {
		t.Fatalf("Encode(%s): %v", OpString(f.Op()), err)
	}
	return out
}

func mustDecode(t *testing.T, raw []byte) Frame {
	t.Helper()
	f, err := Decode(raw)
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	return f
}

func assertGolden(t *testing.T, name string, got []byte, wantHex string) {
	t.Helper()
	want := mustHex(t, wantHex)
	if !bytes.Equal(got, want) {
		t.Errorf("%s bytes\n got: % X\nwant: % X", name, got, want)
	}
}

func TestCRCKnownVector(t *testing.T) {
	// The canonical CRC-16/XMODEM check value for "123456789" is 0x31C3.
	if got := CRC16XMODEM([]byte("123456789")); got != 0x31C3 {
		t.Fatalf("CRC = 0x%04X, want 0x31C3", got)
	}
	if got := CRC16XMODEM(nil); got != 0 {
		t.Fatalf("CRC(empty) = 0x%04X, want 0", got)
	}
}

func TestFrameRoundTrip(t *testing.T) {
	f := Frame{Service: 0x2B, Command: 0x04, Payload: []byte{1, 2, 3}}
	raw, err := Encode(f)
	if err != nil {
		t.Fatal(err)
	}
	if raw[0] != 0x5A || raw[3] != 0 || raw[4] != 0x2B || raw[5] != 0x04 {
		t.Fatalf("header bytes = % X", raw[:6])
	}
	if got := int(raw[1])<<8 | int(raw[2]); got != len(f.Payload)+3 {
		t.Fatalf("length field = %d, want %d", got, len(f.Payload)+3)
	}
	back, err := Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	if back.Op() != f.Op() || !bytes.Equal(back.Payload, f.Payload) {
		t.Fatalf("round trip = %+v, want %+v", back, f)
	}
	// Mutating the decoded payload must not alias the encoded buffer.
	back.Payload[0] = 99
	if raw[6] == 99 {
		t.Fatal("decoded payload aliases the wire buffer")
	}
}

func TestEncodeRejectsOversizedPayload(t *testing.T) {
	_, err := Encode(Frame{Service: 0x01, Command: 0x08, Payload: make([]byte, MaxPayload+1)})
	if !errors.Is(err, ErrBadLength) {
		t.Fatalf("err = %v, want ErrBadLength", err)
	}
}

func TestDecodeRejectsMalformedFrames(t *testing.T) {
	valid := mustEncode(t, NewFrame(OpNoiseRead, MustTLV(1, nil)))
	cases := []struct {
		name string
		raw  []byte
		want error
	}{
		{"empty", nil, ErrTruncated},
		{"too short", valid[:5], ErrTruncated},
		{"bad start", append([]byte{0x5B}, valid[1:]...), ErrBadStart},
		{"bad control", func() []byte { b := bytes.Clone(valid); b[3] = 1; return b }(), ErrBadControl},
		{"zero length", []byte{0x5A, 0x00, 0x00, 0x00, 0x2B, 0x2A, 0x00, 0x00}, ErrBadLength},
		{"length overflow", []byte{0x5A, 0xFF, 0xFF, 0x00, 0x2B, 0x2A, 0x00, 0x00}, ErrBadLength},
		{"truncated payload", valid[:len(valid)-1], ErrTruncated},
		{"trailing bytes", append(bytes.Clone(valid), 0x00), ErrBadLength},
		{"bad crc", func() []byte { b := bytes.Clone(valid); b[len(b)-1] ^= 0xFF; return b }(), ErrBadChecksum},
		{"bad crc header", func() []byte { b := bytes.Clone(valid); b[5] ^= 0x01; return b }(), ErrBadChecksum},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Decode(tc.raw)
			if !errors.Is(err, tc.want) {
				t.Fatalf("Decode err = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestTLVRoundTrip(t *testing.T) {
	cases := []struct {
		name  string
		tag   byte
		value []byte
		want  []byte // full encoding prefix check for short lengths
	}{
		{"empty", 5, nil, []byte{5, 0}},
		{"short", 1, []byte{1, 2}, []byte{1, 2, 1, 2}},
		{"max one-byte length", 2, bytes.Repeat([]byte{'a'}, 127), []byte{2, 127}},
		{"two-byte length 128", 1, bytes.Repeat([]byte{'b'}, 128), []byte{1, 0x81, 0x00}},
		{"two-byte length 300", 0x7E, bytes.Repeat([]byte{'c'}, 300), []byte{0x7E, 0x82, 0x2C}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			enc, err := EncodeTLV(nil, tc.tag, tc.value)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.HasPrefix(enc, tc.want) {
				t.Fatalf("encoding prefix = % X, want % X", enc[:len(tc.want)], tc.want)
			}
			got, err := DecodeTLVs(enc)
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != 1 || got[0].Tag != tc.tag || !bytes.Equal(got[0].Value, tc.value) {
				t.Fatalf("decoded = %+v, want tag %d len %d", got, tc.tag, len(tc.value))
			}
		})
	}
}

func TestTLVHighBitTagIsMasked(t *testing.T) {
	got, err := DecodeTLVs([]byte{0x82, 0x01, 0x2A, 0x81, 0x00})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Tag != 2 || got[0].Value[0] != 0x2A || got[1].Tag != 1 || len(got[1].Value) != 0 {
		t.Fatalf("decoded = %+v", got)
	}
}

func TestTLVEncodeRejectsBadTag(t *testing.T) {
	if _, err := EncodeTLV(nil, 0x81, nil); !errors.Is(err, ErrMalformedTLV) {
		t.Fatalf("err = %v, want ErrMalformedTLV", err)
	}
}

func TestDecodeTLVsRejectsMalformed(t *testing.T) {
	cases := map[string][]byte{
		"missing length":     {0x01},
		"truncated 2-byte":   {0x01, 0x81},
		"non-canonical len":  {0x01, 0x80, 0x05, 1, 2, 3, 4, 5},
		"length past end":    {0x01, 0x05, 1, 2},
		"second tag broken":  {0x01, 0x00, 0x02, 0x04, 0x01},
		"second length only": {0x01, 0x00, 0x02},
	}
	for name, raw := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := DecodeTLVs(raw); !errors.Is(err, ErrMalformedTLV) {
				t.Fatalf("err = %v, want ErrMalformedTLV", err)
			}
		})
	}
}

func TestU32(t *testing.T) {
	if got := U32(0x01020304); !bytes.Equal(got, []byte{1, 2, 3, 4}) {
		t.Fatalf("U32 = % X", got)
	}
	v, err := ReadU32([]byte{0, 0, 0, 7})
	if err != nil || v != 7 {
		t.Fatalf("ReadU32 = %d, %v", v, err)
	}
	if _, err := ReadU32([]byte{1, 2}); !errors.Is(err, ErrMalformedTLV) {
		t.Fatalf("short ReadU32 err = %v", err)
	}
}
