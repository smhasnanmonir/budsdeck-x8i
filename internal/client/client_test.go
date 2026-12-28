package client

import (
	"bytes"
	"context"
	"errors"
	"io"
	"sync"
	"testing"
	"time"

	"budsdeck/internal/earbuds"
	"budsdeck/internal/profile"
	"budsdeck/internal/protocol"
	"budsdeck/internal/transport"
	"budsdeck/internal/transport/demo"
)

func testOptions() Options {
	return Options{ReadWait: 40 * time.Millisecond, WriteWait: 40 * time.Millisecond, ConfirmAttempts: 3, ConfirmDelay: -1}
}

func TestReadAllAgainstDemo(t *testing.T) {
	tr := demo.New(demo.Options{})
	c := NewWithOptions(tr, demo.Device(), testOptions())
	s, err := c.ReadAll(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if s.Battery != (earbuds.Battery{Left: 50, Right: 60, Case: 80}) {
		t.Errorf("battery = %+v", s.Battery)
	}
	if s.Noise != (profile.NoiseState{Mode: profile.NoiseCancelling, Level: profile.LevelUltra}) {
		t.Errorf("noise = %+v", s.Noise)
	}
	if s.Switches != (profile.SwitchStates{AdaptiveANC: true}) {
		t.Errorf("switches = %+v", s.Switches)
	}
	if !s.Dual {
		t.Error("dual = false, want true")
	}
	wantGestures := profile.GestureStates{Tap2Left: 1, Tap2Right: 1, Tap3Left: 1, Tap3Right: 0, Hold: 0}
	if s.Gestures != wantGestures {
		t.Errorf("gestures = %+v", s.Gestures)
	}
	if s.Hold != profile.HoldAll {
		t.Errorf("hold = %b", s.Hold)
	}
	if s.Find.Left || s.Find.Right {
		t.Errorf("find = %+v", s.Find)
	}
	if err := s.Valid(); err != nil {
		t.Errorf("state invalid: %v", err)
	}
}

func TestWritesConfirmOnDemo(t *testing.T) {
	ctx := context.Background()
	tr := demo.New(demo.Options{})
	c := NewWithOptions(tr, demo.Device(), testOptions())

	noise, err := c.SetNoise(ctx, profile.NoiseAwareness, profile.LevelModerate)
	if err != nil || noise != (profile.NoiseState{Mode: profile.NoiseAwareness, Level: profile.LevelModerate}) {
		t.Fatalf("SetNoise = %+v, %v", noise, err)
	}
	if got := tr.Snapshot().Noise; got.Mode != 2 || got.Level != 2 {
		t.Fatalf("demo noise = %+v", got)
	}

	sw, err := c.SetSwitch(ctx, profile.SwitchGameMode, true)
	if err != nil || !sw.GameMode {
		t.Fatalf("SetSwitch game = %+v, %v", sw, err)
	}
	// Spatial is blocked while Adaptive ANC is on.
	if _, err := c.SetSwitch(ctx, profile.SwitchSpatial, true); err == nil {
		t.Fatal("spatial turned on while adaptive ANC is on")
	} else {
		var ve *ValidationError
		if !errors.As(err, &ve) {
			t.Fatalf("conflict err = %T %v, want ValidationError", err, err)
		}
	}
	if tr.Snapshot().Switches.Spatial {
		t.Fatal("demo state changed despite conflict")
	}
	if _, err := c.SetSwitch(ctx, profile.SwitchAdaptiveANC, false); err != nil {
		t.Fatalf("adaptive off: %v", err)
	}
	if _, err := c.SetSwitch(ctx, profile.SwitchSpatial, true); err != nil {
		t.Fatalf("spatial on: %v", err)
	}
	if _, err := c.SetSwitch(ctx, profile.SwitchDynamicBass, true); err == nil {
		t.Fatal("dynamic bass turned on while spatial is on")
	}
	if _, err := c.SetSwitch(ctx, profile.SwitchSpatial, false); err != nil {
		t.Fatalf("spatial off: %v", err)
	}
	if _, err := c.SetSwitch(ctx, profile.SwitchDynamicBass, true); err != nil {
		t.Fatalf("bass on: %v", err)
	}
	if _, err := c.SetSwitch(ctx, profile.SwitchAdaptiveANC, true); err == nil {
		t.Fatal("adaptive turned on while dynamic bass is on")
	}
	if _, err := c.SetSwitch(ctx, profile.SwitchDynamicBass, false); err != nil {
		t.Fatalf("bass off: %v", err)
	}
	if _, err := c.SetSwitch(ctx, profile.SwitchAdaptiveANC, true); err != nil {
		t.Fatalf("adaptive on: %v", err)
	}

	g, err := c.SetGesture(ctx, profile.GestureTap2Left, profile.Tap2Next)
	if err != nil || g.Tap2Left != profile.Tap2Next {
		t.Fatalf("SetGesture = %+v, %v", g, err)
	}
	if _, err := c.SetGesture(ctx, profile.GestureTap3Left, 3); err == nil {
		t.Fatal("tap-three value 3 accepted")
	}
	if tr.Snapshot().Gestures.Tap3Left != profile.Tap3Previous {
		t.Fatal("invalid gesture write changed demo state")
	}

	pair := profile.HoldANC | profile.HoldAwareness
	hold, err := c.SetHoldCycle(ctx, pair)
	if err != nil || hold != pair {
		t.Fatalf("SetHoldCycle = %b, %v", hold, err)
	}
	if _, err := c.SetHoldCycle(ctx, profile.HoldANC); err == nil {
		t.Fatal("single-mode hold cycle accepted")
	}

	find, err := c.Ring(ctx, earbuds.SideLeft, true)
	if err != nil || !find.Left || find.Right {
		t.Fatalf("Ring left = %+v, %v", find, err)
	}
	find, err = c.Ring(ctx, earbuds.SideRight, true)
	if err != nil || !find.Left || !find.Right {
		t.Fatalf("Ring right = %+v, %v", find, err)
	}
	find, err = c.Ring(ctx, earbuds.SideLeft, false)
	if err != nil || find.Left || !find.Right {
		t.Fatalf("Stop left = %+v, %v", find, err)
	}

	dual, err := c.SetDual(ctx, false)
	if err != nil || dual {
		t.Fatalf("SetDual = %v, %v", dual, err)
	}
	if tr.Snapshot().Dual {
		t.Fatal("demo dual still true")
	}
}

func TestValidationHappensBeforeTraffic(t *testing.T) {
	dialed := 0
	f := &fakeDialer{onDial: func() { dialed++ }}
	c := NewWithOptions(f, transport.Device{ID: "x"}, testOptions())
	ctx := context.Background()
	if _, err := c.SetNoise(ctx, profile.NoiseMode(7), profile.LevelUltra); err == nil {
		t.Error("invalid noise mode accepted")
	}
	if _, err := c.SetNoise(ctx, profile.NoiseCancelling, profile.ANCLevel(9)); err == nil {
		t.Error("invalid ANC level accepted")
	}
	if _, err := c.SetGesture(ctx, profile.GestureTap3Left, 3); err == nil {
		t.Error("invalid gesture option accepted")
	}
	if _, err := c.SetGesture(ctx, profile.GestureSetting(9), 0); err == nil {
		t.Error("invalid gesture setting accepted")
	}
	if _, err := c.SetHoldCycle(ctx, profile.HoldANC); err == nil {
		t.Error("invalid hold cycle accepted")
	}
	if _, err := c.Ring(ctx, earbuds.Side(9), true); err == nil {
		t.Error("invalid side accepted")
	}
	if _, err := c.SetSwitch(ctx, profile.SwitchID(9), true); err == nil {
		t.Error("invalid switch accepted")
	}
	for _, err := range []error{
		func() error { _, e := c.SetNoise(ctx, profile.NoiseMode(7), profile.LevelUltra); return e }(),
		func() error { _, e := c.SetHoldCycle(ctx, profile.HoldANC); return e }(),
	} {
		var ve *ValidationError
		if !errors.As(err, &ve) {
			t.Errorf("err = %T (%v), want ValidationError", err, err)
		}
		if IsLinkFailure(err) {
			t.Errorf("validation error %v classified as link failure", err)
		}
	}
	if dialed != 0 {
		t.Fatalf("invalid calls dialed %d times, want 0", dialed)
	}
}

// --- scripted transport -----------------------------------------------------

type fakeDialer struct {
	mu       sync.Mutex
	ops      []protocol.Op
	dialErr  error
	onDial   func()
	respond  func(req protocol.Frame) ([]protocol.Frame, error)
	writeErr error
}

func (f *fakeDialer) Dial(_ context.Context, _ transport.Device) (transport.Link, error) {
	f.mu.Lock()
	f.mu.Unlock()
	if f.dialErr != nil {
		return nil, f.dialErr
	}
	if f.onDial != nil {
		f.onDial()
	}
	return &fakeLink{f: f}, nil
}

func (f *fakeDialer) record(op protocol.Op) {
	f.mu.Lock()
	f.ops = append(f.ops, op)
	f.mu.Unlock()
}

func (f *fakeDialer) recorded() []protocol.Op {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]protocol.Op(nil), f.ops...)
}

type fakeLink struct {
	f      *fakeDialer
	reply  []byte
	offset int
}

func (l *fakeLink) Write(p []byte) error {
	req, err := protocol.Decode(p)
	if err != nil {
		return err
	}
	l.f.record(req.Op())
	if l.f.writeErr != nil {
		return l.f.writeErr
	}
	if l.f.respond == nil {
		return nil
	}
	frames, err := l.f.respond(req)
	if err != nil {
		return err
	}
	var raw bytes.Buffer
	for _, fr := range frames {
		enc, eerr := protocol.Encode(fr)
		if eerr != nil {
			return eerr
		}
		raw.Write(enc)
	}
	l.reply = raw.Bytes()
	return nil
}

func (l *fakeLink) Read(p []byte) (int, error) {
	if l.offset >= len(l.reply) {
		return 0, io.EOF
	}
	n := copy(p, l.reply[l.offset:])
	l.offset += n
	return n, nil
}

func (l *fakeLink) Close() error { return nil }

func switchReadReply(values map[profile.SwitchID]bool) protocol.Frame {
	var entries []byte
	for _, id := range profile.AllSwitches {
		entry := append(protocol.MustTLV(3, protocol.U32(uint32(id.Property().Service))), protocol.MustTLV(4, protocol.U32(uint32(id.Property().Property)))...)
		entry = append(entry, protocol.MustTLV(5, protocol.U32(profile.SwitchValue(values[id])))...)
		entries = append(entries, protocol.MustTLV(2, entry)...)
	}
	return protocol.NewFrame(protocol.OpPropertyRead, protocol.MustTLV(1, entries))
}

func resultOK(op protocol.Op) protocol.Frame {
	return protocol.NewFrame(op, protocol.MustTLV(protocol.TagResult, protocol.U32(protocol.ResultOK)))
}

func TestNoopSwitchDoesNotWrite(t *testing.T) {
	f := &fakeDialer{respond: func(req protocol.Frame) ([]protocol.Frame, error) {
		if req.Op() == protocol.OpPropertyRead {
			return []protocol.Frame{switchReadReply(map[profile.SwitchID]bool{profile.SwitchAdaptiveANC: true})}, nil
		}
		t.Errorf("unexpected request %s", protocol.OpString(req.Op()))
		return nil, nil
	}}
	c := NewWithOptions(f, transport.Device{ID: "x"}, testOptions())
	sw, err := c.SetSwitch(context.Background(), profile.SwitchAdaptiveANC, true)
	if err != nil || !sw.AdaptiveANC {
		t.Fatalf("SetSwitch = %+v, %v", sw, err)
	}
	if ops := f.recorded(); len(ops) != 1 || ops[0] != protocol.OpPropertyRead {
		t.Fatalf("ops = %v, want only the initial property read", ops)
	}
}

func TestWriteNotConfirmedKeepsOldState(t *testing.T) {
	// The earbuds ack the write but keep reporting the old value.
	f := &fakeDialer{respond: func(req protocol.Frame) ([]protocol.Frame, error) {
		switch req.Op() {
		case protocol.OpPropertyRead:
			return []protocol.Frame{switchReadReply(map[profile.SwitchID]bool{profile.SwitchAdaptiveANC: true})}, nil
		case protocol.OpPropertyWrite:
			return []protocol.Frame{resultOK(protocol.OpPropertyWrite)}, nil
		default:
			return nil, nil
		}
	}}
	c := NewWithOptions(f, transport.Device{ID: "x"}, testOptions())
	_, err := c.SetSwitch(context.Background(), profile.SwitchAdaptiveANC, false)
	var nc *NotConfirmedError
	if !errors.As(err, &nc) {
		t.Fatalf("err = %T (%v), want NotConfirmedError", err, err)
	}
	if IsLinkFailure(err) {
		t.Error("NotConfirmedError classified as link failure")
	}
	ops := f.recorded()
	// One initial read, one write, then ConfirmAttempts=3 read-backs.
	want := []protocol.Op{protocol.OpPropertyRead, protocol.OpPropertyWrite, protocol.OpPropertyRead, protocol.OpPropertyRead, protocol.OpPropertyRead}
	if len(ops) != len(want) {
		t.Fatalf("ops = %v, want %v", ops, want)
	}
	for i := range want {
		if ops[i] != want[i] {
			t.Fatalf("ops = %v, want %v", ops, want)
		}
	}
}

func TestWriteRejectionStopsBeforeConfirm(t *testing.T) {
	f := &fakeDialer{respond: func(req protocol.Frame) ([]protocol.Frame, error) {
		switch req.Op() {
		case protocol.OpPropertyRead:
			return []protocol.Frame{switchReadReply(map[profile.SwitchID]bool{})}, nil
		case protocol.OpPropertyWrite:
			return []protocol.Frame{protocol.NewFrame(req.Op(), protocol.MustTLV(protocol.TagResult, protocol.U32(protocol.ResultUnsupported)))}, nil
		default:
			return nil, nil
		}
	}}
	c := NewWithOptions(f, transport.Device{ID: "x"}, testOptions())
	_, err := c.SetSwitch(context.Background(), profile.SwitchGameMode, true)
	var rej *protocol.Rejection
	if !errors.As(err, &rej) || rej.Code != protocol.ResultUnsupported {
		t.Fatalf("err = %T (%v), want Rejection 100003", err, err)
	}
	if IsLinkFailure(err) {
		t.Error("rejection classified as link failure")
	}
	if ops := f.recorded(); len(ops) != 2 {
		t.Fatalf("ops = %v, want read then write only", ops)
	}
}

func TestWriteWithoutAckFallsBackToReadBack(t *testing.T) {
	// The write gets no acknowledgement at all; the next read shows the new value.
	game := false
	f := &fakeDialer{respond: func(req protocol.Frame) ([]protocol.Frame, error) {
		switch req.Op() {
		case protocol.OpPropertyRead:
			return []protocol.Frame{switchReadReply(map[profile.SwitchID]bool{profile.SwitchGameMode: game})}, nil
		case protocol.OpPropertyWrite:
			game = true
			return nil, nil // channel closes with no reply
		default:
			return nil, nil
		}
	}}
	c := NewWithOptions(f, transport.Device{ID: "x"}, testOptions())
	sw, err := c.SetSwitch(context.Background(), profile.SwitchGameMode, true)
	if err != nil || !sw.GameMode {
		t.Fatalf("SetSwitch = %+v, %v", sw, err)
	}
	want := []protocol.Op{protocol.OpPropertyRead, protocol.OpPropertyWrite, protocol.OpPropertyRead}
	ops := f.recorded()
	if len(ops) != len(want) {
		t.Fatalf("ops = %v, want %v", ops, want)
	}
	for i := range want {
		if ops[i] != want[i] {
			t.Fatalf("ops = %v, want %v", ops, want)
		}
	}
}

func TestLinkFailures(t *testing.T) {
	ctx := context.Background()
	// Dial failure.
	f := &fakeDialer{dialErr: errors.New("radio is off")}
	c := NewWithOptions(f, transport.Device{ID: "x"}, testOptions())
	if _, err := c.ReadBattery(ctx); err == nil {
		t.Fatal("ReadBattery succeeded with dial failure")
	} else {
		var le *LinkError
		if !errors.As(err, &le) || le.Stage != "connect" || !IsLinkFailure(err) {
			t.Fatalf("err = %T (%v), want connect LinkError", err, err)
		}
	}
	// No reply at all.
	f = &fakeDialer{respond: func(protocol.Frame) ([]protocol.Frame, error) { return nil, nil }}
	c = NewWithOptions(f, transport.Device{ID: "x"}, testOptions())
	if _, err := c.ReadBattery(ctx); !errors.Is(err, ErrNoResponse) || !IsLinkFailure(err) {
		t.Fatalf("err = %v, want ErrNoResponse link failure", err)
	}
	// Receive error after the request is sent.
	f = &fakeDialer{
		writeErr: errors.New("adapter removed"),
		respond:  func(protocol.Frame) ([]protocol.Frame, error) { return nil, nil },
	}
	c = NewWithOptions(f, transport.Device{ID: "x"}, testOptions())
	if _, err := c.ReadBattery(ctx); err == nil || !IsLinkFailure(err) {
		t.Fatalf("write error = %v, want link failure", err)
	} else {
		var le *LinkError
		if !errors.As(err, &le) || le.Stage != "send" {
			t.Fatalf("write failure = %+v, want send LinkError", le)
		}
	}
}

func TestMalformedReplyIsProtocolError(t *testing.T) {
	bad := protocol.NewFrame(protocol.OpBattery, protocol.MustTLV(2, []byte{10, 20})) // tag 2 needs 3 bytes
	f := &fakeDialer{respond: func(protocol.Frame) ([]protocol.Frame, error) {
		return []protocol.Frame{bad}, nil
	}}
	c := NewWithOptions(f, transport.Device{ID: "x"}, testOptions())
	_, err := c.ReadBattery(context.Background())
	var pe *ProtocolError
	if !errors.As(err, &pe) {
		t.Fatalf("err = %T (%v), want ProtocolError", err, err)
	}
	if !IsLinkFailure(err) {
		t.Error("protocol error should be a link failure")
	}
}

func TestExchangeSkipsNotificationsAndTrailingNotice(t *testing.T) {
	battery := protocol.NewFrame(protocol.OpBattery, append(
		append(protocol.MustTLV(1, []byte{50}), protocol.MustTLV(2, []byte{50, 60, 80})...),
		protocol.MustTLV(3, []byte{0, 0, 0})...))
	push := protocol.NewFrame(0x2B38, []byte{1, 2, 3})
	f := &fakeDialer{respond: func(req protocol.Frame) ([]protocol.Frame, error) {
		return []protocol.Frame{push, battery}, nil
	}}
	c := NewWithOptions(f, transport.Device{ID: "x"}, testOptions())
	got, err := c.ReadBattery(context.Background())
	if err != nil || got != (earbuds.Battery{Left: 50, Right: 60, Case: 80}) {
		t.Fatalf("ReadBattery = %+v, %v", got, err)
	}

	// A property reply followed by the 01 3E notice: the first frame wins and
	// the trailing notice is ignored.
	var propEntries []byte
	for _, id := range profile.AllSwitches {
		entry := append(append(protocol.MustTLV(3, protocol.U32(4)), protocol.MustTLV(4, protocol.U32(uint32(id.Property().Property)))...), protocol.MustTLV(5, protocol.U32(0))...)
		propEntries = append(propEntries, protocol.MustTLV(2, entry)...)
	}
	propReply := protocol.NewFrame(protocol.OpPropertyRead, protocol.MustTLV(1, propEntries))
	notice := protocol.NewFrame(0x013E, protocol.MustTLV(1, []byte{0, 0, 0, 0}))
	f = &fakeDialer{respond: func(req protocol.Frame) ([]protocol.Frame, error) {
		if req.Op() == protocol.OpPropertyRead {
			return []protocol.Frame{propReply, notice}, nil
		}
		return nil, nil
	}}
	c = NewWithOptions(f, transport.Device{ID: "x"}, testOptions())
	switches, err := c.ReadSwitches(context.Background())
	if err != nil {
		t.Fatalf("ReadSwitches = %v", err)
	}
	if switches != (profile.SwitchStates{}) {
		t.Fatalf("switches = %+v, want all off", switches)
	}
}
