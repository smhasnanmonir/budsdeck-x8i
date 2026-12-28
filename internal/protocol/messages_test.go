package protocol

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestGoldenBattery(t *testing.T) {
	assertGolden(t, "battery TX", mustEncode(t, BuildBatteryQuery()),
		"5A 00 09 00 01 08 01 00 02 00 03 00 FB B9")

	rx := mustHex(t, "5A 00 10 00 01 08 01 01 32 02 03 32 3C 50 03 03 00 00 00 BB B4")
	got, err := ParseBattery(mustDecode(t, rx))
	if err != nil {
		t.Fatal(err)
	}
	if want := (BatteryReading{Left: 50, Right: 60, Case: 80}); got != want {
		t.Fatalf("battery = %+v, want %+v", got, want)
	}
}

func TestGoldenNoise(t *testing.T) {
	assertGolden(t, "noise query TX", mustEncode(t, BuildNoiseQuery()),
		"5A 00 05 00 2B 2A 01 00 42 7E")

	rx := mustHex(t, "5A 00 07 00 2B 2A 01 02 03 01 50 43")
	got, err := ParseNoise(mustDecode(t, rx))
	if err != nil {
		t.Fatal(err)
	}
	if got.Level != 3 || got.Mode != 1 {
		t.Fatalf("noise = %+v, want level 3 mode 1", got)
	}

	// Live capture while in Awareness: payload 01 02 03 02.
	live := mustHex(t, "5A 00 07 00 2B 2A 01 02 03 02 60 20")
	got, err = ParseNoise(mustDecode(t, live))
	if err != nil {
		t.Fatal(err)
	}
	if got.Level != 3 || got.Mode != 2 {
		t.Fatalf("noise = %+v, want level 3 mode 2", got)
	}
}

func TestNoiseWriteUsesModeThenLevel(t *testing.T) {
	f, err := BuildNoiseWrite(1, 3) // ANC, Ultra
	if err != nil {
		t.Fatal(err)
	}
	// Read order is [level, mode]; write order is reversed: [mode, level].
	if want := []byte{1, 2, 1, 3}; !bytes.Equal(f.Payload, want) {
		t.Fatalf("payload = % X, want % X", f.Payload, want)
	}
	if f.Op() != OpNoiseWrite {
		t.Fatalf("op = %s", OpString(f.Op()))
	}
}

func TestNoiseValidation(t *testing.T) {
	if _, err := BuildNoiseWrite(3, 0); err == nil {
		t.Fatal("mode 3 must be rejected")
	}
	if _, err := BuildNoiseWrite(0, 4); err == nil {
		t.Fatal("level 4 must be rejected")
	}
	bad := mustHex(t, "5A 00 07 00 2B 2A 01 02 03 05 0B 64") // mode 5
	if _, err := ParseNoise(mustDecodeWithValidCRC(t, 0x2B2A, []byte{1, 2, 3, 5})); err == nil {
		t.Fatalf("ParseNoise accepted invalid mode; forged frame decoded=%v", bad)
	}
}

func mustDecodeWithValidCRC(t *testing.T, op Op, payload []byte) Frame {
	t.Helper()
	return mustDecode(t, mustEncode(t, NewFrame(op, payload)))
}

func TestGoldenFind(t *testing.T) {
	assertGolden(t, "find state TX", mustEncode(t, BuildFindStateQuery()),
		"5A 00 07 00 2B 76 01 00 02 00 83 2A")

	rx := mustHex(t, "5A 00 09 00 2B 76 01 01 00 02 01 00 E8 7F")
	got, err := ParseFindState(mustDecode(t, rx))
	if err != nil {
		t.Fatal(err)
	}
	if got.Left || got.Right {
		t.Fatalf("find = %+v, want both idle", got)
	}
	ringing := mustHex(t, "5A 00 09 00 2B 76 01 01 01 02 01 00 00 00")
	_ = ringing // CRC checked through the builder below instead of hand arithmetic
	frame := mustDecodeWithValidCRC(t, OpFindState, MustTLV(1, []byte{1}) /* left */)
	_ = frame
	payload := append(MustTLV(1, []byte{1}), MustTLV(2, []byte{0})...)
	got, err = ParseFindState(mustDecodeWithValidCRC(t, OpFindState, payload))
	if err != nil {
		t.Fatal(err)
	}
	if !got.Left || got.Right {
		t.Fatalf("find = %+v, want left ringing only", got)
	}
}

func TestFindWriteAndValidation(t *testing.T) {
	f, err := BuildFindWrite(SideLeft, true)
	if err != nil {
		t.Fatal(err)
	}
	if want := []byte{1, 1, 1, 2, 1, 1}; !bytes.Equal(f.Payload, want) {
		t.Fatalf("payload = % X, want % X", f.Payload, want)
	}
	stop, err := BuildFindWrite(SideRight, false)
	if err != nil {
		t.Fatal(err)
	}
	if want := []byte{1, 1, 2, 2, 1, 0}; !bytes.Equal(stop.Payload, want) {
		t.Fatalf("stop payload = % X, want % X", stop.Payload, want)
	}
	if _, err := BuildFindWrite(0, true); err == nil {
		t.Fatal("side 0 must be rejected")
	}
	if _, err := BuildFindWrite(3, true); err == nil {
		t.Fatal("side 3 must be rejected")
	}
	for _, payload := range [][]byte{
		append(MustTLV(1, []byte{2}), MustTLV(2, []byte{2})...), // flag 2
		append(MustTLV(1, []byte{2}), MustTLV(2, []byte{1, 1})...),
		MustTLV(1, []byte{0}), // missing tag 2
	} {
		if _, err := ParseFindState(mustDecodeWithValidCRC(t, OpFindState, payload)); err == nil {
			t.Fatalf("ParseFindState accepted payload % X", payload)
		}
	}
}

func TestGoldenHoldCycle(t *testing.T) {
	assertGolden(t, "hold cycle TX", mustEncode(t, BuildHoldCycleQuery()),
		"5A 00 07 00 2B 19 01 00 02 00 FF 0F")

	rx := mustHex(t, "5A 00 09 00 2B 19 01 01 02 02 01 02 1C A6")
	got, err := ParseHoldCycle(mustDecode(t, rx))
	if err != nil {
		t.Fatal(err)
	}
	if got != 2 {
		t.Fatalf("hold cycle = %d, want 2", got)
	}
}

func TestGoldenHoldCycleWrite(t *testing.T) {
	f, err := BuildHoldCycleWrite(2)
	if err != nil {
		t.Fatal(err)
	}
	assertGolden(t, "hold cycle write TX", mustEncode(t, f),
		"5A 00 09 00 2B 18 01 01 02 02 01 02 A4 C7")

	// Live reply observed: 2B 18 03 01 00 52 D4 (tag 3 ack, not an error).
	ack := mustDecode(t, mustHex(t, "5A 00 06 00 2B 18 03 01 00 52 D4"))
	if rej, ok, err := IsRejection(ack); err != nil || ok {
		t.Fatalf("ack treated as rejection: %v %v", rej, err)
	}
}

func TestHoldCycleValidation(t *testing.T) {
	for _, v := range []HoldCycleValue{0, 5, 255} {
		if _, err := BuildHoldCycleWrite(v); err == nil {
			t.Fatalf("hold cycle %d must be rejected", v)
		}
	}
	for _, payload := range [][]byte{
		append(MustTLV(1, []byte{1}), MustTLV(2, []byte{2})...), // mismatch
		append(MustTLV(1, []byte{0}), MustTLV(2, []byte{0})...), // out of range
		MustTLV(2, []byte{2}), // missing tag 1
	} {
		if _, err := ParseHoldCycle(mustDecodeWithValidCRC(t, OpHoldCycleRead, payload)); err == nil {
			t.Fatalf("ParseHoldCycle accepted payload % X", payload)
		}
	}
}

func TestGoldenDual(t *testing.T) {
	assertGolden(t, "dual TX", mustEncode(t, BuildDualQuery()),
		"5A 00 05 00 2B 2E 01 00 9E BE")
	rx := mustHex(t, "5A 00 06 00 2B 2E 01 01 01 27 E5")
	got, err := ParseDual(mustDecode(t, rx))
	if err != nil {
		t.Fatal(err)
	}
	if !got {
		t.Fatal("dual = false, want true")
	}
	if want := []byte{1, 1, 0}; !bytes.Equal(BuildDualWrite(false).Payload, want) {
		t.Fatalf("dual off payload = % X", BuildDualWrite(false).Payload)
	}
	if _, err := ParseDual(mustDecodeWithValidCRC(t, OpDualRead, MustTLV(1, []byte{2}))); err == nil {
		t.Fatal("ParseDual accepted value 2")
	}
}

func TestGoldenResultFrames(t *testing.T) {
	// Unsupported command replies: tag 7F, value 100003.
	for _, raw := range []string{
		"5A 00 09 00 2B 6D 7F 04 00 01 86 A3 2C 95",
		"5A 00 09 00 2B 70 7F 04 00 01 86 A3 F1 E4",
		"5A 00 09 00 2B 17 7F 04 00 01 86 A3 5B BA",
	} {
		f := mustDecode(t, mustHex(t, raw))
		code, ok, err := ParseResult(f)
		if err != nil || !ok || code != ResultUnsupported {
			t.Fatalf("%s: result = %d, %v, %v", raw, code, ok, err)
		}
		rej, isRej, err := IsRejection(f)
		if err != nil || !isRej || rej == nil || rej.Code != 100003 {
			t.Fatalf("%s: rejection = %+v, %v, %v", raw, rej, isRej, err)
		}
		if !strings.Contains(rej.Error(), "do not support") {
			t.Fatalf("unsupported message = %q", rej.Error())
		}
	}
	// Property write success: tag 7F, value 100000.
	okFrame := mustDecode(t, mustHex(t, "5A 00 09 00 01 39 7F 04 00 01 86 A0 DD B3"))
	code, ok, err := ParseResult(okFrame)
	if err != nil || !ok || code != ResultOK {
		t.Fatalf("result = %d, %v, %v", code, ok, err)
	}
	if rej, isRej, err := IsRejection(okFrame); err != nil || isRej || rej != nil {
		t.Fatalf("success frame treated as rejection: %v %v %v", rej, isRej, err)
	}
	// A plain ack without a result TLV is neither success TLV nor rejection.
	ack := mustDecode(t, mustHex(t, "5A 00 06 00 2B 18 03 01 00 52 D4"))
	if code, ok, err := ParseResult(ack); err != nil || ok || code != 0 {
		t.Fatalf("ack result = %d, %v, %v", code, ok, err)
	}
	// Live find write reply: echoed side in tag 1 plus tag 7F holding 0. The
	// ring starts, so code 0 alongside data must not be treated as rejection.
	findAck := mustDecode(t, mustHex(t, "5A 00 0C 00 2B 73 01 01 01 7F 04 00 00 00 00 03 A0"))
	if code, ok, err := ParseResult(findAck); err != nil || !ok || code != 0 {
		t.Fatalf("find ack result = %d, %v, %v", code, ok, err)
	}
	if rej, isRej, err := IsRejection(findAck); err != nil || isRej || rej != nil {
		t.Fatalf("find ack treated as rejection: %v %v %v", rej, isRej, err)
	}
	// Malformed result length.
	bad := mustDecodeWithValidCRC(t, 0x0139, MustTLV(TagResult, []byte{0, 1}))
	if _, _, err := ParseResult(bad); !errors.Is(err, ErrMalformedTLV) {
		t.Fatalf("bad result err = %v, want ErrMalformedTLV", err)
	}
}

func TestGoldenSwitchPropertyRead(t *testing.T) {
	ids := []PropertyID{{4, 0}, {4, 1}, {4, 2}, {4, 3}}
	f, err := BuildPropertyRead(ids)
	if err != nil {
		t.Fatal(err)
	}
	assertGolden(t, "switch read TX", mustEncode(t, f),
		`5A 00 45 00 01 3A 01 40 02 0E 03 04 00 00 00 04 04 04 00 00 00 00 05 00 02 0E 03 04 00 00 00 04 04 04 00 00 00 01 05 00 02 0E 03 04 00 00 00 04 04 04 00 00 00 02 05 00 02 0E 03 04 00 00 00 04 04 04 00 00 00 03 05 00 0A 0A`)

	rx := mustHex(t, `5A 00 55 00 01 3A 81 50 82 12 03 04 00 00 00 04 04 04 00 00 00 00 05 04 00 00 00 00 82 12 03 04 00 00 00 04 04 04 00 00 00 01 05 04 00 00 00 00 82 12 03 04 00 00 00 04 04 04 00 00 00 02 05 04 00 00 00 00 82 12 03 04 00 00 00 04 04 04 00 00 00 03 05 04 00 00 00 01 74 66`)
	vals, err := ParsePropertyRead(mustDecode(t, rx))
	if err != nil {
		t.Fatal(err)
	}
	assertPropertyValues(t, vals, []uint32{0, 0, 0, 1})
}

func TestGoldenGesturePropertyRead(t *testing.T) {
	ids := []PropertyID{{5, 2}, {5, 3}, {5, 5}, {5, 6}, {6, 1}}
	f, err := BuildPropertyRead(ids)
	if err != nil {
		t.Fatal(err)
	}
	assertGolden(t, "gesture read TX", mustEncode(t, f),
		`5A 00 55 00 01 3A 01 50 02 0E 03 04 00 00 00 05 04 04 00 00 00 02 05 00 02 0E 03 04 00 00 00 05 04 04 00 00 00 03 05 00 02 0E 03 04 00 00 00 05 04 04 00 00 00 05 05 00 02 0E 03 04 00 00 00 05 04 04 00 00 00 06 05 00 02 0E 03 04 00 00 00 06 04 04 00 00 00 01 05 00 C4 66`)

	rx := mustHex(t, `5A 00 69 00 01 3A 81 64 82 12 03 04 00 00 00 05 04 04 00 00 00 02 05 04 00 00 00 01 82 12 03 04 00 00 00 05 04 04 00 00 00 03 05 04 00 00 00 01 82 12 03 04 00 00 00 05 04 04 00 00 00 05 05 04 00 00 00 01 82 12 03 04 00 00 00 05 04 04 00 00 00 06 05 04 00 00 00 00 82 12 03 04 00 00 00 06 04 04 00 00 00 01 05 04 00 00 00 00 A4 A0`)
	vals, err := ParsePropertyRead(mustDecode(t, rx))
	if err != nil {
		t.Fatal(err)
	}
	assertPropertyValues(t, vals, []uint32{1, 1, 1, 0, 0})
}

func assertPropertyValues(t *testing.T, got []PropertyValue, want []uint32) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %d properties, want %d: %+v", len(got), len(want), got)
	}
	for i := range want {
		if got[i].Value != want[i] {
			t.Errorf("property %d (%s) = %d, want %d", i, got[i].ID, got[i].Value, want[i])
		}
	}
}

func TestGoldenPropertyWrite(t *testing.T) {
	f := BuildPropertyWrite(PropertyID{4, 2}, 0) // observed live no-op write
	assertGolden(t, "property write TX", mustEncode(t, f),
		"5A 00 15 00 01 39 01 04 00 00 00 04 02 04 00 00 00 02 03 04 00 00 00 00 0D 17")
	ack := mustHex(t, "5A 00 09 00 01 39 7F 04 00 01 86 A0 DD B3")
	if code, ok, err := ParseResult(mustDecode(t, ack)); err != nil || !ok || code != ResultOK {
		t.Fatalf("property write ack = %d %v %v", code, ok, err)
	}
}

func TestPropertyReadValidation(t *testing.T) {
	if _, err := BuildPropertyRead(nil); err == nil {
		t.Fatal("empty read must be rejected")
	}
	eight := make([]PropertyID, 8)
	for i := range eight {
		eight[i] = PropertyID{Service: 4, Property: byte(i)}
	}
	if _, err := BuildPropertyRead(eight); err == nil {
		t.Fatal("batch of 8 must be rejected")
	}
	if _, err := BuildPropertyRead(eight[:7]); err != nil {
		t.Fatalf("batch of 7 must be accepted: %v", err)
	}
	if _, err := BuildPropertyRead([]PropertyID{{4, 0}, {4, 0}}); err == nil {
		t.Fatal("duplicate property must be rejected")
	}
}

func TestParsePropertyReadRejectsMalformed(t *testing.T) {
	entry := func(svc, prop byte, val []byte) []byte {
		b := append(MustTLV(3, U32(uint32(svc))), MustTLV(4, U32(uint32(prop)))...)
		return MustTLV(2, append(b, MustTLV(5, val)...))
	}
	cases := map[string][]byte{
		"not tag 1":       MustTLV(2, nil),
		"empty container": MustTLV(1, nil),
		"entry tag not 2": MustTLV(1, MustTLV(3, nil)),
		"missing value": func() []byte {
			b := append(MustTLV(3, U32(4)), MustTLV(4, U32(0))...)
			return MustTLV(1, MustTLV(2, b))
		}(),
		"short value":   MustTLV(1, entry(4, 0, []byte{0, 1})),
		"short service": MustTLV(1, MustTLV(2, append(MustTLV(3, []byte{4}), append(MustTLV(4, U32(0)), MustTLV(5, U32(1))...)...))),
		"duplicate": func() []byte {
			// Two entries for 4.0 with whole-byte-aligned values.
			one := entry(4, 0, U32(1))
			return MustTLV(1, append(one, one...))
		}(),
	}
	for name, payload := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := ParsePropertyRead(mustDecodeWithValidCRC(t, OpPropertyRead, payload)); err == nil {
				t.Fatalf("accepted malformed payload % X", payload)
			}
		})
	}
	// Wrong reply op is rejected.
	if _, err := ParsePropertyRead(mustDecode(t, mustHex(t, "5A 00 07 00 2B 2A 01 02 03 01 50 43"))); err == nil {
		t.Fatal("ParsePropertyRead accepted a noise frame")
	}
}

func TestGuardAllowlist(t *testing.T) {
	allowed := []Frame{
		BuildBatteryQuery(),
		BuildNoiseQuery(),
		mustNoErr(t, func() (Frame, error) { return BuildNoiseWrite(0, 0) }),
		BuildFindStateQuery(),
		mustNoErr(t, func() (Frame, error) { return BuildFindWrite(SideLeft, false) }),
		BuildHoldCycleQuery(),
		mustNoErr(t, func() (Frame, error) { return BuildHoldCycleWrite(1) }),
		BuildDualQuery(),
		BuildDualWrite(true),
		mustNoErr(t, func() (Frame, error) { return BuildPropertyRead([]PropertyID{{4, 0}}) }),
		BuildPropertyWrite(PropertyID{4, 0}, 1),
	}
	for _, f := range allowed {
		if err := CheckOutgoing(f); err != nil {
			t.Errorf("allowed op %s refused: %v", OpString(f.Op()), err)
		}
	}
	forbidden := []struct {
		f    Frame
		name string
	}{
		{NewFrame(0x010D, nil), "factory reset"},
		{NewFrame(0x0113, nil), "connection legality"},
		{NewFrame(0x2B34, []byte{1}), "unpair action"},
		{NewFrame(0x0930, nil), "firmware service"},
		{NewFrame(0x0A00, nil), "log service"},
		{NewFrame(0xC001, nil), "temperature service"},
		{NewFrame(0x2B6D, nil), "EQ read (unverified)"},
		{NewFrame(0x2B70, nil), "legacy game mode"},
		{NewFrame(0x2B17, nil), "legacy hold read"},
		{NewFrame(0x2B33, nil), "paired peer list"},
	}
	for _, tc := range forbidden {
		err := CheckOutgoing(tc.f)
		var fe *ForbiddenError
		if !errors.As(err, &fe) {
			t.Errorf("%s (%s): err = %v, want ForbiddenError", tc.name, OpString(tc.f.Op()), err)
			continue
		}
		if !strings.Contains(err.Error(), "refusing") {
			t.Errorf("%s: message = %q", tc.name, err.Error())
		}
	}
}

func mustNoErr(t *testing.T, fn func() (Frame, error)) Frame {
	t.Helper()
	f, err := fn()
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func TestParsePropertyRequest(t *testing.T) {
	ids := []PropertyID{{4, 0}, {5, 2}}
	f, err := BuildPropertyRead(ids)
	if err != nil {
		t.Fatal(err)
	}
	got, err := ParsePropertyRequest(f)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != len(ids) || got[0] != ids[0] || got[1] != ids[1] {
		t.Fatalf("parsed = %v, want %v", got, ids)
	}
	// A response with 4-byte values is not a valid request.
	entry := append(MustTLV(3, U32(4)), MustTLV(4, U32(0))...)
	resp := NewFrame(OpPropertyRead, MustTLV(1, MustTLV(2, append(entry, MustTLV(5, U32(1))...))))
	if _, err := ParsePropertyRequest(resp); err == nil {
		t.Fatal("response accepted as request")
	}
	if _, err := ParsePropertyRequest(BuildNoiseQuery()); err == nil {
		t.Fatal("noise frame accepted as property request")
	}
}
