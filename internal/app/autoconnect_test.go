package app

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"budsdeck/internal/earbuds"
	"budsdeck/internal/profile"
	"budsdeck/internal/transport"
	"budsdeck/internal/transport/demo"
)

const autoTestAddr = "12:34:56:78:9A:BC"

// x8iEntry is the paired X8i as Windows lists it, optionally already connected.
func x8iEntry(connected bool) transport.Device {
	return transport.Device{
		ID:          autoTestAddr,
		Name:        "HONOR CHOICE Earbuds X8i",
		Address:     autoTestAddr,
		Paired:      true,
		Connected:   connected,
		Recommended: true,
	}
}

// autoRuntime builds a runtime whose discovery returns whatever discover
// reports at call time, with the demo simulator as the live dialer.
func autoRuntime(discover func() []transport.Device, dial transport.Transport) transport.Runtime {
	if dial == nil {
		dial = demo.New(demo.Options{})
	}
	return transport.Runtime{
		Discover: func(context.Context) ([]transport.Device, error) {
			return discover(), nil
		},
		Transport:  dial,
		Demo:       demo.New(demo.Options{}),
		DemoDevice: demo.Device(),
	}
}

func TestBootAutoConnectsWhenEarbudsAreAlreadyConnected(t *testing.T) {
	d := demo.New(demo.Options{})
	ct := &countingTransport{base: d}
	rt := autoRuntime(func() []transport.Device { return []transport.Device{x8iEntry(true)} }, ct)
	a := New(rt, Options{Inline: true, NoToasts: true, PollInterval: -1})
	a.clock = func() time.Time { return testClock }

	a.Boot()

	if got := a.UI.Phase.Peek(); got != PhaseConnected {
		t.Fatalf("phase = %v, want connected (banner %+v)", got, a.UI.Banner.Peek())
	}
	if got := a.UI.Mode.Peek(); got != ModeLive {
		t.Errorf("mode = %v, want live", got)
	}
	if got := a.UI.Page.Peek(); got != PageHome {
		t.Errorf("page = %v, want Home opened without pressing Connect", got)
	}
	if got := a.UI.Device.Peek(); got != x8iEntry(true) {
		t.Errorf("device = %+v", got)
	}
	if ct.dials.Load() == 0 {
		t.Error("no session was opened automatically")
	}
	st := a.UI.State.Peek()
	if st.Battery != (earbuds.Battery{Left: 50, Right: 60, Case: 80}) {
		t.Errorf("battery = %+v", st.Battery)
	}
	if st.Noise != (profile.NoiseState{Mode: profile.NoiseCancelling, Level: profile.LevelUltra}) {
		t.Errorf("noise = %+v", st.Noise)
	}
	if !st.Switches.AdaptiveANC || !st.Dual || st.Hold != profile.HoldAll {
		t.Errorf("state = %+v", st)
	}
	if b := a.UI.Banner.Peek(); b.Title != "" {
		t.Errorf("unexpected banner after auto-connect: %+v", b)
	}
	if a.UI.SyncedAt.Peek().IsZero() || len(a.UI.Pending.Peek()) != 0 {
		t.Errorf("syncedAt=%v pending=%v", a.UI.SyncedAt.Peek(), a.UI.Pending.Peek())
	}
	if got := a.UI.ConnectingID.Peek(); got != "" {
		t.Errorf("connecting ID left set: %q", got)
	}
}

func TestBootStaysOnConnectScreenWithoutConnectedX8i(t *testing.T) {
	ct := &countingTransport{base: demo.New(demo.Options{})}
	devs := []transport.Device{
		// Remembered X8i, but not connected in Windows.
		{ID: "x8i", Name: "HONOR CHOICE Earbuds X8i", Address: autoTestAddr, Paired: true, Recommended: true},
		// Another device that is connected must never be opened automatically.
		{ID: "speaker", Name: "Living Room Speaker", Address: "AA:BB:CC:DD:EE:FF", Paired: true, Connected: true},
	}
	a := New(autoRuntime(func() []transport.Device { return devs }, ct), Options{Inline: true, NoToasts: true, PollInterval: -1})

	a.Boot()

	if a.UI.Phase.Peek() != PhaseIdle || a.UI.Page.Peek() != PageConnect {
		t.Fatalf("phase=%v page=%v, want idle on connect screen", a.UI.Phase.Peek(), a.UI.Page.Peek())
	}
	if ct.dials.Load() != 0 {
		t.Errorf("dialed %d times without a connected X8i", ct.dials.Load())
	}
	if b := a.UI.Banner.Peek(); b.Title != "" {
		t.Errorf("unexpected banner: %+v", b)
	}
	if got := len(a.UI.Devices.Peek()); got != 2 {
		t.Errorf("devices = %d, want 2", got)
	}
}

func TestScanAutoConnectsLaterButNotAfterChangeDevice(t *testing.T) {
	var connected atomic.Bool
	ct := &countingTransport{base: demo.New(demo.Options{})}
	a := New(autoRuntime(func() []transport.Device { return []transport.Device{x8iEntry(connected.Load())} }, ct),
		Options{Inline: true, NoToasts: true, PollInterval: -1})

	a.Boot()
	if a.UI.Phase.Peek() != PhaseIdle || ct.dials.Load() != 0 {
		t.Fatalf("boot without connection: phase=%v dials=%d", a.UI.Phase.Peek(), ct.dials.Load())
	}

	// The earbuds connect to Windows; pressing Scan again opens the app.
	connected.Store(true)
	a.ScanDevices()
	if a.UI.Phase.Peek() != PhaseConnected || a.UI.Page.Peek() != PageHome || a.UI.Mode.Peek() != ModeLive {
		t.Fatalf("after scan: phase=%v page=%v mode=%v", a.UI.Phase.Peek(), a.UI.Page.Peek(), a.UI.Mode.Peek())
	}
	dials := ct.dials.Load()

	// "Change device" returns to the list, and scanning there must not pull
	// the user back into the earbuds they just left.
	a.Disconnect()
	if a.UI.Page.Peek() != PageConnect || a.UI.Phase.Peek() != PhaseIdle {
		t.Fatalf("after disconnect: phase=%v page=%v", a.UI.Phase.Peek(), a.UI.Page.Peek())
	}
	a.ScanDevices()
	if a.UI.Page.Peek() != PageConnect || a.UI.Phase.Peek() != PhaseIdle {
		t.Fatalf("scan after Change device auto-connected: phase=%v page=%v", a.UI.Phase.Peek(), a.UI.Page.Peek())
	}
	if ct.dials.Load() != dials {
		t.Errorf("scan after Change device dialed: %d -> %d", dials, ct.dials.Load())
	}

	// Choosing the device explicitly still works.
	a.Connect(a.UI.Devices.Peek()[0])
	if a.UI.Phase.Peek() != PhaseConnected || a.UI.Page.Peek() != PageHome {
		t.Fatalf("manual connect after Change device: phase=%v page=%v", a.UI.Phase.Peek(), a.UI.Page.Peek())
	}
}

type failingDialTransport struct {
	base transport.Transport
	fail atomic.Bool
}

func (f *failingDialTransport) Dial(ctx context.Context, dev transport.Device) (transport.Link, error) {
	if f.fail.Load() {
		return nil, errors.New("rfcomm channel refused (test)")
	}
	return f.base.Dial(ctx, dev)
}

func TestAutoConnectFailureShowsBannerAndAllowsRetry(t *testing.T) {
	ft := &failingDialTransport{base: demo.New(demo.Options{})}
	ft.fail.Store(true)
	a := New(autoRuntime(func() []transport.Device { return []transport.Device{x8iEntry(true)} }, ft),
		Options{Inline: true, NoToasts: true, PollInterval: -1})

	a.Boot()

	if a.UI.Phase.Peek() != PhaseIdle || a.UI.Page.Peek() != PageConnect {
		t.Fatalf("after failed auto-connect: phase=%v page=%v", a.UI.Phase.Peek(), a.UI.Page.Peek())
	}
	b := a.UI.Banner.Peek()
	if b.Tone != ToneError || b.Title == "" || b.Detail == "" {
		t.Fatalf("banner = %+v, want a connection error", b)
	}
	if len(a.UI.Devices.Peek()) != 1 {
		t.Errorf("device list lost after failed auto-connect: %+v", a.UI.Devices.Peek())
	}
	if got := a.UI.ConnectingID.Peek(); got != "" {
		t.Errorf("connecting ID left set after failure: %q", got)
	}

	// Once the link works, pressing Connect must still open the app.
	ft.fail.Store(false)
	a.Connect(x8iEntry(true))
	if a.UI.Phase.Peek() != PhaseConnected || a.UI.Page.Peek() != PageHome {
		t.Fatalf("manual retry: phase=%v page=%v banner=%+v", a.UI.Phase.Peek(), a.UI.Page.Peek(), a.UI.Banner.Peek())
	}
	if b := a.UI.Banner.Peek(); b.Title != "" {
		t.Errorf("error banner left after successful retry: %+v", b)
	}
}

func TestNoAutoConnectOptionKeepsScansManual(t *testing.T) {
	ct := &countingTransport{base: demo.New(demo.Options{})}
	a := New(autoRuntime(func() []transport.Device { return []transport.Device{x8iEntry(true)} }, ct),
		Options{Inline: true, NoToasts: true, PollInterval: -1, NoAutoConnect: true})

	a.Boot()
	if a.UI.Phase.Peek() != PhaseIdle || a.UI.Page.Peek() != PageConnect {
		t.Fatalf("NoAutoConnect boot: phase=%v page=%v", a.UI.Phase.Peek(), a.UI.Page.Peek())
	}
	a.ScanDevices()
	if a.UI.Phase.Peek() != PhaseIdle || a.UI.Page.Peek() != PageConnect {
		t.Fatalf("NoAutoConnect scan: phase=%v page=%v", a.UI.Phase.Peek(), a.UI.Page.Peek())
	}
	if ct.dials.Load() != 0 {
		t.Errorf("dialed %d times with NoAutoConnect", ct.dials.Load())
	}
	// The explicit Connect button still opens the session.
	a.Connect(x8iEntry(true))
	if a.UI.Phase.Peek() != PhaseConnected || a.UI.Page.Peek() != PageHome {
		t.Fatalf("manual connect: phase=%v page=%v", a.UI.Phase.Peek(), a.UI.Page.Peek())
	}
	if b := a.UI.Banner.Peek(); b.Title != "" {
		t.Errorf("unexpected banner: %+v", b)
	}
}
