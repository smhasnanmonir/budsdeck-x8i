package demo

import (
	"context"
	"errors"
	"io"
	"testing"

	"budsdeck/internal/profile"
	"budsdeck/internal/protocol"
)

func mustResult(t *testing.T, f protocol.Frame) uint32 {
	t.Helper()
	code, ok, err := protocol.ParseResult(f)
	if err != nil || !ok {
		t.Fatalf("no result TLV in %s reply: ok=%v err=%v", protocol.OpString(f.Op()), ok, err)
	}
	return code
}

// exchange is a tiny protocol round-trip helper local to the demo tests.
func exchange(t *testing.T, tr *Transport, req protocol.Frame) protocol.Frame {
	t.Helper()
	ctx := context.Background()
	raw, err := protocol.Encode(req)
	if err != nil {
		t.Fatal(err)
	}
	link, err := tr.Dial(ctx, Device())
	if err != nil {
		t.Fatal(err)
	}
	defer link.Close()
	if err := link.Write(raw); err != nil {
		t.Fatal(err)
	}
	var in []byte
	buf := make([]byte, 512)
	for {
		n, err := link.Read(buf)
		in = append(in, buf[:n]...)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	reply, err := protocol.Decode(in)
	if err != nil {
		t.Fatalf("decode reply: %v\nraw: % X", err, in)
	}
	return reply
}

func TestInitialStateMatchesReference(t *testing.T) {
	tr := New(Options{})
	s := tr.Snapshot()
	if s.Battery != (protocol.BatteryReading{Left: 50, Right: 60, Case: 80}) {
		t.Errorf("battery = %+v", s.Battery)
	}
	if s.Noise.Mode != uint8(profile.NoiseCancelling) || s.Noise.Level != uint8(profile.LevelUltra) {
		t.Errorf("noise = %+v", s.Noise)
	}
	if !s.Switches.AdaptiveANC || s.Switches.Spatial || s.Switches.DynamicBass || s.Switches.GameMode {
		t.Errorf("switches = %+v", s.Switches)
	}
	if s.Gestures != (profile.GestureStates{Tap2Left: 1, Tap2Right: 1, Tap3Left: 1, Tap3Right: 0, Hold: 0}) {
		t.Errorf("gestures = %+v", s.Gestures)
	}
	if s.Hold != profile.HoldAll || !s.Dual || s.Find.Left || s.Find.Right {
		t.Errorf("hold=%b dual=%v find=%+v", s.Hold, s.Dual, s.Find)
	}
}

func TestReadsDecodeWithProtocolParsers(t *testing.T) {
	tr := New(Options{})

	batt, err := protocol.ParseBattery(exchange(t, tr, protocol.BuildBatteryQuery()))
	if err != nil || batt != (protocol.BatteryReading{Left: 50, Right: 60, Case: 80}) {
		t.Fatalf("battery = %+v, %v", batt, err)
	}
	noise, err := protocol.ParseNoise(exchange(t, tr, protocol.BuildNoiseQuery()))
	if err != nil || noise != (protocol.NoiseReading{Level: 3, Mode: 1}) {
		t.Fatalf("noise = %+v, %v", noise, err)
	}
	switches, err := protocol.ParsePropertyRead(exchange(t, tr, mustPropRead(t, profile.SwitchReadBatch)))
	if err != nil || len(switches) != 4 || switches[3].Value != 1 || switches[0].Value != 0 {
		t.Fatalf("switches = %+v, %v", switches, err)
	}
	gestures, err := protocol.ParsePropertyRead(exchange(t, tr, mustPropRead(t, profile.GestureReadBatch)))
	if err != nil || len(gestures) != 5 || gestures[0].Value != 1 || gestures[3].Value != 0 {
		t.Fatalf("gestures = %+v, %v", gestures, err)
	}
	hold, err := protocol.ParseHoldCycle(exchange(t, tr, protocol.BuildHoldCycleQuery()))
	if err != nil || hold != 2 {
		t.Fatalf("hold = %d, %v", hold, err)
	}
	find, err := protocol.ParseFindState(exchange(t, tr, protocol.BuildFindStateQuery()))
	if err != nil || find.Left || find.Right {
		t.Fatalf("find = %+v, %v", find, err)
	}
	dual, err := protocol.ParseDual(exchange(t, tr, protocol.BuildDualQuery()))
	if err != nil || !dual {
		t.Fatalf("dual = %v, %v", dual, err)
	}
}

func mustPropRead(t *testing.T, ids []protocol.PropertyID) protocol.Frame {
	t.Helper()
	f, err := protocol.BuildPropertyRead(ids)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func TestWritesUpdateStateAndAck(t *testing.T) {
	tr := New(Options{})

	// Game mode property write: acknowledged with result 100000 and applied.
	reply := exchange(t, tr, protocol.BuildPropertyWrite(profile.PropGameMode, 1))
	code, ok, err := protocol.ParseResult(reply)
	if err != nil || !ok || code != protocol.ResultOK {
		t.Fatalf("property write ack = %d %v %v", code, ok, err)
	}
	if !tr.Snapshot().Switches.GameMode {
		t.Fatal("game mode not applied")
	}

	// Noise write uses [mode, level].
	noiseWrite, err := protocol.BuildNoiseWrite(uint8(profile.NoiseAwareness), uint8(profile.LevelModerate))
	if err != nil {
		t.Fatal(err)
	}
	if reply := exchange(t, tr, noiseWrite); mustResult(t, reply) != protocol.ResultOK {
		t.Fatalf("noise write result = %d", mustResult(t, reply))
	}
	if got := tr.Snapshot().Noise; got.Mode != 2 || got.Level != 2 {
		t.Fatalf("noise state = %+v", got)
	}

	// Hold cycle write: same value in both tags, ack has tag 3 only.
	holdWrite, err := protocol.BuildHoldCycleWrite(3)
	if err != nil {
		t.Fatal(err)
	}
	ack := exchange(t, tr, holdWrite)
	if _, isRej, err := protocol.IsRejection(ack); err != nil || isRej {
		t.Fatalf("hold ack rejected: %v %v", isRej, err)
	}
	if tr.Snapshot().Hold != profile.HoldANC|profile.HoldAwareness {
		t.Fatalf("hold state = %b", tr.Snapshot().Hold)
	}

	// Find left ring on and off.
	on, _ := protocol.BuildFindWrite(protocol.SideLeft, true)
	if mustResult(t, exchange(t, tr, on)) != protocol.ResultOK {
		t.Fatal("find write failed")
	}
	if !tr.Snapshot().Find.Left || tr.Snapshot().Find.Right {
		t.Fatalf("find state = %+v", tr.Snapshot().Find)
	}
	off, _ := protocol.BuildFindWrite(protocol.SideLeft, false)
	_ = exchange(t, tr, off)
	if tr.Snapshot().Find.Left {
		t.Fatal("find did not stop")
	}

	// Dual connection off.
	if mustResult(t, exchange(t, tr, protocol.BuildDualWrite(false))) != protocol.ResultOK {
		t.Fatal("dual write failed")
	}
	if tr.Snapshot().Dual {
		t.Fatal("dual still on")
	}
}

func TestInvalidWritesAreRejected(t *testing.T) {
	tr := New(Options{})
	// Unknown property (6.1 is valid; 4.9 is not).
	reply := exchange(t, tr, protocol.BuildPropertyWrite(protocol.PropertyID{Service: 4, Property: 9}, 1))
	if rej, ok, err := protocol.IsRejection(reply); err != nil || !ok || rej.Code != protocol.ResultUnsupported {
		t.Fatalf("unknown property reply = %v %v %v", rej, ok, err)
	}
	// Invalid gesture value for tap-three (3 is not allowed there).
	reply = exchange(t, tr, protocol.BuildPropertyWrite(profile.PropTap3Left, 3))
	if rej, ok, _ := protocol.IsRejection(reply); !ok || rej.Code != protocol.ResultUnsupported {
		t.Fatalf("bad gesture value reply = %v", rej)
	}
	if got := tr.Snapshot().Gestures.Tap3Left; got != 1 {
		t.Fatalf("invalid write changed state to %d", got)
	}
	// Invalid hold cycle value in a raw frame.
	badHold := protocol.NewFrame(protocol.OpHoldCycleWrite, append(protocol.MustTLV(1, []byte{9}), protocol.MustTLV(2, []byte{9})...))
	if rej, ok, _ := protocol.IsRejection(exchange(t, tr, badHold)); !ok || rej.Code != protocol.ResultUnsupported {
		t.Fatalf("bad hold reply = %v", rej)
	}
	// An allowed read for a property this device does not expose returns 100003.
	badRead, err := protocol.BuildPropertyRead([]protocol.PropertyID{{Service: 4, Property: 9}})
	if err != nil {
		t.Fatal(err)
	}
	unsupported := exchange(t, tr, badRead)
	if rej, ok, _ := protocol.IsRejection(unsupported); !ok || rej.Code != protocol.ResultUnsupported {
		t.Fatalf("unsupported property reply = %v", rej)
	}
}

func TestDemoTransportRejectsUnsafeCommands(t *testing.T) {
	tr := New(Options{})
	link, err := tr.Dial(context.Background(), Device())
	if err != nil {
		t.Fatal(err)
	}
	defer link.Close()
	raw, _ := protocol.Encode(protocol.NewFrame(0x010D, nil)) // factory reset
	err = link.Write(raw)
	var fe *protocol.ForbiddenError
	if !errors.As(err, &fe) {
		t.Fatalf("factory reset write err = %v, want ForbiddenError", err)
	}
}

func TestDialRespectsContext(t *testing.T) {
	tr := New(Options{ConnectDelay: 5_000_000_000})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := tr.Dial(ctx, Device()); !errors.Is(err, context.Canceled) {
		t.Fatalf("Dial err = %v, want context.Canceled", err)
	}
}
