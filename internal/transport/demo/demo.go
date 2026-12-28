// Package demo provides an in-memory HONOR CHOICE Earbuds X8i that speaks the
// real MBB protocol. It lets the app be explored and tested end to end
// without Bluetooth hardware, using the same client and validation paths.
package demo

import (
	"context"
	"fmt"
	"io"
	"sync"
	"time"

	"budsdeck/internal/profile"
	"budsdeck/internal/protocol"
	"budsdeck/internal/transport"
)

// Options tune the simulator's timing.
type Options struct {
	// ConnectDelay delays each Dial, as RFCOMM setup does on real hardware.
	ConnectDelay time.Duration
	// WriteDelay delays the reply to a write, as the earbuds do.
	WriteDelay time.Duration
}

// Snapshot is a copy of the simulator's internal state, for tests.
type Snapshot struct {
	Battery  protocol.BatteryReading
	Noise    protocol.NoiseReading
	Switches profile.SwitchStates
	Gestures profile.GestureStates
	Hold     profile.HoldModes
	Find     protocol.FindReading
	Dual     bool
}

// Transport simulates one X8i. It is safe for concurrent use.
type Transport struct {
	opts Options

	mu    sync.Mutex
	state Snapshot
}

// Device returns the demo device entry shown on the connect screen.
func Device() transport.Device {
	return transport.Device{
		ID:          "demo:x8i",
		Name:        profile.DeviceName + " · Demo",
		Address:     "DEMO",
		Recommended: true,
		Demo:        true,
	}
}

// New creates a demo X8i preloaded with the state captured from the reference
// screenshots and the live read-only probe.
func New(opts Options) *Transport {
	return &Transport{
		opts: opts,
		state: Snapshot{
			Battery:  protocol.BatteryReading{Left: 50, Right: 60, Case: 80},
			Noise:    protocol.NoiseReading{Level: uint8(profile.LevelUltra), Mode: uint8(profile.NoiseCancelling)},
			Switches: profile.SwitchStates{AdaptiveANC: true},
			Gestures: profile.GestureStates{
				Tap2Left:  profile.Tap2PlayPause,
				Tap2Right: profile.Tap2PlayPause,
				Tap3Left:  profile.Tap3Previous,
				Tap3Right: profile.Tap3Next,
				Hold:      profile.HoldNoiseControl,
			},
			Hold: profile.HoldAll,
			Find: protocol.FindReading{},
			Dual: true,
		},
	}
}

// Snapshot returns a copy of the simulator state.
func (t *Transport) Snapshot() Snapshot {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.state
}

// Dial opens a simulated one-exchange link.
func (t *Transport) Dial(ctx context.Context, _ transport.Device) (transport.Link, error) {
	if err := sleepCtx(ctx, t.opts.ConnectDelay); err != nil {
		return nil, err
	}
	return &link{t: t, ctx: ctx}, nil
}

func sleepCtx(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

type link struct {
	t      *Transport
	ctx    context.Context
	mu     sync.Mutex
	reply  []byte
	offset int
	closed bool
}

func (l *link) Write(p []byte) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closed {
		return io.ErrClosedPipe
	}
	if l.reply != nil {
		return fmt.Errorf("demo: one request per link")
	}
	req, err := protocol.Decode(p)
	if err != nil {
		return err
	}
	if err := protocol.CheckOutgoing(req); err != nil {
		return err
	}
	if err := sleepCtx(l.ctx, l.t.opts.WriteDelay); err != nil {
		return err
	}
	reply := l.t.handle(req)
	raw, err := protocol.Encode(reply)
	if err != nil {
		return err
	}
	l.reply = raw
	return nil
}

func (l *link) Read(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closed {
		return 0, io.EOF
	}
	if l.offset >= len(l.reply) {
		return 0, io.EOF
	}
	n := copy(p, l.reply[l.offset:])
	l.offset += n
	return n, nil
}

func (l *link) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.closed = true
	return nil
}

func resultFrame(op protocol.Op, code uint32) protocol.Frame {
	return protocol.NewFrame(op, protocol.MustTLV(protocol.TagResult, protocol.U32(code)))
}

// handle processes one request against the simulated device state.
func (t *Transport) handle(req protocol.Frame) protocol.Frame {
	t.mu.Lock()
	defer t.mu.Unlock()
	op := req.Op()
	switch op {
	case protocol.OpBattery:
		payload := protocol.MustTLV(1, []byte{t.state.Battery.Left})
		payload = append(payload, protocol.MustTLV(2, []byte{t.state.Battery.Left, t.state.Battery.Right, t.state.Battery.Case})...)
		payload = append(payload, protocol.MustTLV(3, []byte{0, 0, 0})...)
		return protocol.NewFrame(op, payload)

	case protocol.OpNoiseRead:
		return protocol.NewFrame(op, protocol.MustTLV(1, []byte{t.state.Noise.Level, t.state.Noise.Mode}))

	case protocol.OpNoiseWrite:
		tlvs, err := protocol.DecodeTLVs(req.Payload)
		if err != nil {
			return resultFrame(op, protocol.ResultUnsupported)
		}
		raw, ok := protocol.FindTLV(tlvs, 1)
		if !ok || len(raw) != 2 || raw[0] > protocol.NoiseModeMax || raw[1] > protocol.LevelMax {
			return resultFrame(op, protocol.ResultUnsupported)
		}
		// Write order is [mode, level].
		t.state.Noise = protocol.NoiseReading{Mode: raw[0], Level: raw[1]}
		return resultFrame(op, protocol.ResultOK)

	case protocol.OpPropertyRead:
		ids, err := protocol.ParsePropertyRequest(req)
		if err != nil {
			return resultFrame(op, protocol.ResultUnsupported)
		}
		var entries []byte
		for _, id := range ids {
			val, ok := t.propertyValue(id)
			if !ok {
				return resultFrame(op, protocol.ResultUnsupported)
			}
			entry := append(protocol.MustTLV(3, protocol.U32(uint32(id.Service))), protocol.MustTLV(4, protocol.U32(uint32(id.Property)))...)
			entry = append(entry, protocol.MustTLV(5, protocol.U32(val))...)
			entries = append(entries, protocol.MustTLV(2, entry)...)
		}
		return protocol.NewFrame(op, protocol.MustTLV(1, entries))

	case protocol.OpPropertyWrite:
		tlvs, err := protocol.DecodeTLVs(req.Payload)
		if err != nil {
			return resultFrame(op, protocol.ResultUnsupported)
		}
		svcRaw, ok1 := protocol.FindTLV(tlvs, 1)
		propRaw, ok2 := protocol.FindTLV(tlvs, 2)
		valRaw, ok3 := protocol.FindTLV(tlvs, 3)
		svc, e1 := protocol.ReadU32(svcRaw)
		prop, e2 := protocol.ReadU32(propRaw)
		val, e3 := protocol.ReadU32(valRaw)
		if !ok1 || !ok2 || !ok3 || e1 != nil || e2 != nil || e3 != nil || svc > 0xFF || prop > 0xFF {
			return resultFrame(op, protocol.ResultUnsupported)
		}
		id := protocol.PropertyID{Service: byte(svc), Property: byte(prop)}
		if !t.setPropertyValue(id, val) {
			return resultFrame(op, protocol.ResultUnsupported)
		}
		return resultFrame(op, protocol.ResultOK)

	case protocol.OpFindState:
		left, right := boolByte(t.state.Find.Left), boolByte(t.state.Find.Right)
		payload := append(protocol.MustTLV(1, []byte{left}), protocol.MustTLV(2, []byte{right})...)
		return protocol.NewFrame(op, payload)

	case protocol.OpFindWrite:
		tlvs, err := protocol.DecodeTLVs(req.Payload)
		if err != nil {
			return resultFrame(op, protocol.ResultUnsupported)
		}
		sideRaw, ok1 := protocol.FindTLV(tlvs, 1)
		ringRaw, ok2 := protocol.FindTLV(tlvs, 2)
		if !ok1 || !ok2 || len(sideRaw) != 1 || len(ringRaw) != 1 || ringRaw[0] > 1 {
			return resultFrame(op, protocol.ResultUnsupported)
		}
		switch sideRaw[0] {
		case protocol.SideLeft:
			t.state.Find.Left = ringRaw[0] == 1
		case protocol.SideRight:
			t.state.Find.Right = ringRaw[0] == 1
		default:
			return resultFrame(op, protocol.ResultUnsupported)
		}
		return resultFrame(op, protocol.ResultOK)

	case protocol.OpHoldCycleRead:
		v, _ := profile.HoldCycleValue(t.state.Hold)
		payload := append(protocol.MustTLV(1, []byte{v}), protocol.MustTLV(2, []byte{v})...)
		return protocol.NewFrame(op, payload)

	case protocol.OpHoldCycleWrite:
		tlvs, err := protocol.DecodeTLVs(req.Payload)
		if err != nil {
			return resultFrame(op, protocol.ResultUnsupported)
		}
		a, ok1 := protocol.FindTLV(tlvs, 1)
		b, ok2 := protocol.FindTLV(tlvs, 2)
		if !ok1 || !ok2 || len(a) != 1 || len(b) != 1 || a[0] != b[0] {
			return resultFrame(op, protocol.ResultUnsupported)
		}
		bits, ok := profile.HoldModesFromValue(a[0])
		if !ok {
			return resultFrame(op, protocol.ResultUnsupported)
		}
		t.state.Hold = bits
		// Matches the real earbud's acknowledgement: tag 3, one zero byte.
		return protocol.NewFrame(op, protocol.MustTLV(3, []byte{0}))

	case protocol.OpDualRead:
		return protocol.NewFrame(op, protocol.MustTLV(1, []byte{boolByte(t.state.Dual)}))

	case protocol.OpDualWrite:
		tlvs, err := protocol.DecodeTLVs(req.Payload)
		if err != nil {
			return resultFrame(op, protocol.ResultUnsupported)
		}
		raw, ok := protocol.FindTLV(tlvs, 1)
		if !ok || len(raw) != 1 || raw[0] > 1 {
			return resultFrame(op, protocol.ResultUnsupported)
		}
		t.state.Dual = raw[0] == 1
		return resultFrame(op, protocol.ResultOK)

	default:
		return resultFrame(op, protocol.ResultUnsupported)
	}
}

func boolByte(b bool) byte {
	if b {
		return 1
	}
	return 0
}

func (t *Transport) propertyValue(id protocol.PropertyID) (uint32, bool) {
	if sw, ok := switchForProperty(id); ok {
		return profile.SwitchValue(t.state.Switches.On(sw)), true
	}
	if g, ok := gestureForProperty(id); ok {
		return t.state.Gestures.Value(g), true
	}
	return 0, false
}

func (t *Transport) setPropertyValue(id protocol.PropertyID, value uint32) bool {
	if sw, ok := switchForProperty(id); ok {
		on, err := profile.ParseSwitchValue(value)
		if err != nil {
			return false
		}
		t.state.Switches = t.state.Switches.With(sw, on)
		return true
	}
	if g, ok := gestureForProperty(id); ok {
		if err := profile.ValidateGesture(g, value); err != nil {
			return false
		}
		t.state.Gestures = t.state.Gestures.With(g, value)
		return true
	}
	return false
}

func switchForProperty(id protocol.PropertyID) (profile.SwitchID, bool) {
	for _, sw := range profile.AllSwitches {
		if sw.Property() == id {
			return sw, true
		}
	}
	return 0, false
}

func gestureForProperty(id protocol.PropertyID) (profile.GestureSetting, bool) {
	for _, g := range profile.AllGestures {
		if g.Property() == id {
			return g, true
		}
	}
	return 0, false
}
