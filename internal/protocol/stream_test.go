package protocol

import (
	"bytes"
	"errors"
	"testing"
)

func TestDecodeSomeMultipleAndPartial(t *testing.T) {
	rx1 := mustHex(t, "5A 00 10 00 01 08 01 01 32 02 03 32 3C 50 03 03 00 00 00 BB B4")
	notice := mustHex(t, "5A 00 09 00 01 3E 01 04 00 00 00 00 32 2C")
	full := append(bytes.Clone(rx1), notice...)

	frames, rest, err := DecodeSome(append(bytes.Clone(full), notice[:5]...))
	if err != nil {
		t.Fatal(err)
	}
	if len(frames) != 2 || len(rest) != 5 {
		t.Fatalf("frames=%d rest=%d", len(frames), len(rest))
	}
	if frames[0].Op() != OpBattery || frames[1].Op() != 0x013E {
		t.Fatalf("ops = %s, %s", OpString(frames[0].Op()), OpString(frames[1].Op()))
	}
	if !bytes.Equal(rest, notice[:5]) {
		t.Fatalf("rest = % X", rest)
	}

	// Feed the remainder after the full frame arrives.
	frames2, rest2, err := DecodeSome(append(rest, notice[5:]...))
	if err != nil {
		t.Fatal(err)
	}
	if len(frames2) != 1 || frames2[0].Op() != 0x013E || len(rest2) != 0 {
		t.Fatalf("frames2=%v rest2=% X", frames2, rest2)
	}
}

func TestDecodeSomeErrors(t *testing.T) {
	valid := mustEncode(t, NewFrame(OpNoiseRead, MustTLV(1, nil)))
	if _, _, err := DecodeSome([]byte{0x00, 0x00}); !errors.Is(err, ErrBadStart) {
		t.Fatalf("bad start err = %v", err)
	}
	if _, _, err := DecodeSome([]byte{0x5A, 0x00, 0x01}); !errors.Is(err, ErrBadLength) {
		t.Fatalf("short length err = %v", err)
	}
	if _, _, err := DecodeSome([]byte{0x5A, 0xFF, 0xFF, 0x00}); !errors.Is(err, ErrBadLength) {
		t.Fatalf("huge length err = %v", err)
	}
	bad := bytes.Clone(valid)
	bad[len(bad)-1] ^= 0x01
	if _, _, err := DecodeSome(bad); !errors.Is(err, ErrBadChecksum) {
		t.Fatalf("bad crc err = %v", err)
	}
	badControl := bytes.Clone(valid)
	badControl[3] = 0x02
	if _, _, err := DecodeSome(badControl); !errors.Is(err, ErrBadControl) {
		t.Fatalf("bad control err = %v", err)
	}
	// A prefix shorter than three bytes is incomplete, not an error.
	frames, rest, err := DecodeSome([]byte{0x5A, 0x00})
	if err != nil || len(frames) != 0 || len(rest) != 2 {
		t.Fatalf("frames=%d rest=% X err=%v", len(frames), rest, err)
	}
}

func TestDecodeSomeEmpty(t *testing.T) {
	frames, rest, err := DecodeSome(nil)
	if err != nil || len(frames) != 0 || len(rest) != 0 {
		t.Fatalf("frames=%d rest=%v err=%v", len(frames), rest, err)
	}
}
