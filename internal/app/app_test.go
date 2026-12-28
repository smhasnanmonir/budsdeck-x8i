package app

import (
	"context"
	"errors"
	"io"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"budsdeck/internal/client"
	"budsdeck/internal/content"
	"budsdeck/internal/earbuds"
	"budsdeck/internal/profile"
	"budsdeck/internal/protocol"
	"budsdeck/internal/transport"
	"budsdeck/internal/transport/demo"
)

var testClock = time.Date(2026, 12, 28, 9, 30, 0, 0, time.UTC)

// countingTransport wraps a transport and counts dials.
type countingTransport struct {
	base  transport.Transport
	dials atomic.Int64
}

func (c *countingTransport) Dial(ctx context.Context, dev transport.Device) (transport.Link, error) {
	c.dials.Add(1)
	return c.base.Dial(ctx, dev)
}

func connectedDemo(t *testing.T) (*App, *demo.Transport, *countingTransport) {
	t.Helper()
	d := demo.New(demo.Options{})
	ct := &countingTransport{base: d}
	a := New(transport.Runtime{Transport: ct, Demo: d, DemoDevice: demo.Device()}, Options{Inline: true, NoToasts: true, PollInterval: -1})
	a.clock = func() time.Time { return testClock }
	a.ConnectDemo()
	if got := a.UI.Phase.Peek(); got != PhaseConnected {
		t.Fatalf("phase = %v, want connected (banner %+v)", got, a.UI.Banner.Peek())
	}
	return a, d, ct
}

func TestScanDevicesSortsAndReportsErrors(t *testing.T) {
	discoverErr := error(nil)
	rt := transport.Runtime{
		Discover: func(context.Context) ([]transport.Device, error) {
			if discoverErr != nil {
				return nil, discoverErr
			}
			return []transport.Device{
				{ID: "1", Name: "Zed"},
				{ID: "2", Name: "HONOR CHOICE Earbuds X8i", Recommended: true},
				{ID: "3", Name: "Alpha", Connected: true},
			}, nil
		},
	}
	a := New(rt, Options{Inline: true, NoToasts: true, PollInterval: -1})
	a.Boot()
	devs := a.UI.Devices.Peek()
	if len(devs) != 3 || devs[0].ID != "2" || devs[1].ID != "3" {
		t.Fatalf("devices = %+v", devs)
	}
	if a.UI.Scanning.Peek() {
		t.Error("still scanning after scan finished")
	}
	// Boot is idempotent.
	a.Boot()
	if len(a.UI.Devices.Peek()) != 3 {
		t.Error("second Boot rescanned")
	}

	discoverErr = errors.New("bluetooth service is off")
	a.ScanDevices()
	if a.UI.ScanError.Peek() != "bluetooth service is off" {
		t.Errorf("scan error = %q", a.UI.ScanError.Peek())
	}
	if a.UI.Scanning.Peek() {
		t.Error("still scanning after error")
	}
}

func TestConnectDemoAndInitialState(t *testing.T) {
	a, _, _ := connectedDemo(t)
	if a.UI.Mode.Peek() != ModeDemo || a.UI.Page.Peek() != PageHome {
		t.Fatalf("mode=%v page=%v", a.UI.Mode.Peek(), a.UI.Page.Peek())
	}
	if a.UI.Device.Peek().ID != demo.Device().ID {
		t.Errorf("device = %+v", a.UI.Device.Peek())
	}
	if got := a.UI.SyncedAt.Peek(); !got.Equal(testClock) {
		t.Errorf("synced at = %v, want %v", got, testClock)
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
	if len(a.UI.Pending.Peek()) != 0 {
		t.Errorf("pending = %v", a.UI.Pending.Peek())
	}
	if b := a.UI.Banner.Peek(); b.Title != "" {
		t.Errorf("banner = %+v", b)
	}
}

func TestSetNoiseConfirmsAndUpdatesDemo(t *testing.T) {
	a, d, _ := connectedDemo(t)
	a.SetNoise(profile.NoiseAwareness, profile.LevelModerate)
	st := a.UI.State.Peek()
	if st.Noise != (profile.NoiseState{Mode: profile.NoiseAwareness, Level: profile.LevelModerate}) {
		t.Fatalf("noise = %+v", st.Noise)
	}
	if got := d.Snapshot().Noise; got.Mode != 2 || got.Level != 2 {
		t.Fatalf("demo noise = %+v", got)
	}
	// Invalid values are refused with a warning and no state change.
	a.SetNoise(profile.NoiseMode(7), profile.LevelModerate)
	if b := a.UI.Banner.Peek(); b.Tone != ToneWarning || b.Title == "" {
		t.Errorf("invalid noise banner = %+v", b)
	}
	if a.UI.State.Peek().Noise.Mode != profile.NoiseAwareness {
		t.Error("invalid noise changed state")
	}
}

func TestMutexRefusesBeforeTraffic(t *testing.T) {
	a, _, ct := connectedDemo(t)
	before := ct.dials.Load()
	a.SetSwitch(profile.SwitchSpatial, true)
	if ct.dials.Load() != before {
		t.Fatalf("blocked switch dialed %d times", ct.dials.Load()-before)
	}
	b := a.UI.Banner.Peek()
	if b.Tone != ToneWarning || b.Title != content.BannerConflictTitle {
		t.Fatalf("banner = %+v", b)
	}
	if a.UI.State.Peek().Switches.Spatial {
		t.Fatal("spatial on despite conflict")
	}

	// Turn Adaptive ANC off, then Spatial on; Dynamic bass is blocked by Spatial.
	a.SetSwitch(profile.SwitchAdaptiveANC, false)
	if a.UI.State.Peek().Switches.AdaptiveANC {
		t.Fatal("adaptive still on")
	}
	a.SetSwitch(profile.SwitchSpatial, true)
	if !a.UI.State.Peek().Switches.Spatial {
		t.Fatalf("spatial not on; banner %+v", a.UI.Banner.Peek())
	}
	if b := a.UI.Banner.Peek(); b.Title != "" {
		t.Errorf("warning banner not cleared after success: %+v", b)
	}
	before = ct.dials.Load()
	a.SetSwitch(profile.SwitchDynamicBass, true)
	if ct.dials.Load() != before {
		t.Fatal("blocked bass produced traffic")
	}
	if a.UI.State.Peek().Switches.DynamicBass {
		t.Fatal("bass on while spatial is on")
	}
	// Game mode is always allowed.
	a.SetSwitch(profile.SwitchGameMode, true)
	if !a.UI.State.Peek().Switches.GameMode {
		t.Fatalf("game mode not on; banner %+v", a.UI.Banner.Peek())
	}
}

func TestShortcutHoldAndRingFlows(t *testing.T) {
	a, d, ct := connectedDemo(t)

	// Invalid gesture is refused without traffic.
	before := ct.dials.Load()
	a.SetGesture(profile.GestureTap3Left, 3)
	if ct.dials.Load() != before {
		t.Fatal("invalid gesture produced traffic")
	}
	if b := a.UI.Banner.Peek(); b.Tone != ToneWarning {
		t.Errorf("invalid gesture banner = %+v", b)
	}
	a.SetGesture(profile.GestureTap2Left, profile.Tap2Next)
	if got := a.UI.State.Peek().Gestures.Tap2Left; got != profile.Tap2Next {
		t.Fatalf("tap2 left = %d, banner %+v", got, a.UI.Banner.Peek())
	}
	if got := d.Snapshot().Gestures.Tap2Left; got != profile.Tap2Next {
		t.Fatalf("demo tap2 left = %d", got)
	}

	// Hold cycle: all three -> uncheck Off -> ANC+Awareness.
	a.ToggleHoldMode(profile.HoldOff)
	want := profile.HoldANC | profile.HoldAwareness
	if got := a.UI.State.Peek().Hold; got != want {
		t.Fatalf("hold = %b, want %b (banner %+v)", got, want, a.UI.Banner.Peek())
	}
	if got := d.Snapshot().Hold; got != want {
		t.Fatalf("demo hold = %b", got)
	}
	// Unchecking another mode would leave a single mode: refused locally.
	before = ct.dials.Load()
	a.ToggleHoldMode(profile.HoldAwareness)
	if ct.dials.Load() != before {
		t.Fatal("invalid cycle toggle produced traffic")
	}
	if a.UI.State.Peek().Hold != want {
		t.Fatal("invalid toggle changed state")
	}
	if b := a.UI.Banner.Peek(); b.Detail != content.ShortcutsHoldModesBlockedHint {
		t.Errorf("blocked cycle banner = %+v", b)
	}
	// Re-checking Off returns to all three.
	a.ToggleHoldMode(profile.HoldOff)
	if a.UI.State.Peek().Hold != profile.HoldAll {
		t.Fatalf("hold = %b, want all", a.UI.State.Peek().Hold)
	}

	// Ring both sides, then stop left.
	a.Ring(earbuds.SideLeft, true)
	if f := a.UI.State.Peek().Find; !f.Left || f.Right {
		t.Fatalf("find after left ring = %+v", f)
	}
	a.Ring(earbuds.SideRight, true)
	if f := a.UI.State.Peek().Find; !f.Left || !f.Right {
		t.Fatalf("find after right ring = %+v", f)
	}
	a.Ring(earbuds.SideLeft, false)
	if f := a.UI.State.Peek().Find; f.Left || !f.Right {
		t.Fatalf("find after left stop = %+v", f)
	}
	if f := d.Snapshot().Find; f.Left || !f.Right {
		t.Fatalf("demo find = %+v", f)
	}

	// Dual connection.
	a.SetDual(false)
	if a.UI.State.Peek().Dual {
		t.Fatalf("dual still on; banner %+v", a.UI.Banner.Peek())
	}

	// Invalid side is refused without traffic.
	before = ct.dials.Load()
	a.Ring(earbuds.Side(9), true)
	if ct.dials.Load() != before {
		t.Fatal("invalid side produced traffic")
	}
}

// gateTransport blocks every Dial until gate is closed, to observe pending
// state while an operation is in flight.
type gateTransport struct {
	base transport.Transport
	mu   sync.Mutex
	gate chan struct{}
}

func (g *gateTransport) setGate(ch chan struct{}) {
	g.mu.Lock()
	g.gate = ch
	g.mu.Unlock()
}

func (g *gateTransport) Dial(ctx context.Context, dev transport.Device) (transport.Link, error) {
	g.mu.Lock()
	gate := g.gate
	g.mu.Unlock()
	select {
	case <-gate:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	return g.base.Dial(ctx, dev)
}

func pumpPosts(posts chan func()) {
	for {
		select {
		case fn := <-posts:
			fn()
		default:
			return
		}
	}
}

func waitFor(t *testing.T, what string, cond func() bool, pump func()) {
	t.Helper()
	deadline := time.Now().Add(4 * time.Second)
	for time.Now().Before(deadline) {
		pump()
		if cond() {
			return
		}
		time.Sleep(2 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

func TestAsyncPendingAndStaleResultAfterDisconnect(t *testing.T) {
	base := demo.New(demo.Options{})
	gate := make(chan struct{})
	gt := &gateTransport{base: base, gate: gate}
	posts := make(chan func(), 256)
	a := New(transport.Runtime{Transport: gt, Demo: base, DemoDevice: demo.Device()}, Options{NoToasts: true, PollInterval: -1})
	a.clock = func() time.Time { return testClock }
	a.postFn = func(fn func()) { posts <- fn }
	pump := func() { pumpPosts(posts) }

	dev := transport.Device{ID: "dev1", Name: "HONOR CHOICE Earbuds X8i", Address: "12:34:56:78:9A:BC", Recommended: true}
	a.Connect(dev)
	if a.UI.Phase.Peek() != PhaseConnecting || a.UI.ConnectingID.Peek() != "dev1" {
		t.Fatalf("phase=%v connectingID=%q", a.UI.Phase.Peek(), a.UI.ConnectingID.Peek())
	}
	close(gate)
	waitFor(t, "connected", func() bool { return a.UI.Phase.Peek() == PhaseConnected }, pump)
	if a.UI.Mode.Peek() != ModeLive || !a.UI.SyncedAt.Peek().Equal(testClock) {
		t.Fatalf("mode=%v synced=%v", a.UI.Mode.Peek(), a.UI.SyncedAt.Peek())
	}

	// Hold the next write in Dial and observe pending state.
	gate2 := make(chan struct{})
	gt.setGate(gate2)
	a.SetNoise(profile.NoiseAwareness, profile.LevelCozy)
	if !a.UI.Pending.Peek()[KeyNoise] {
		t.Fatalf("pending = %v, want noise pending", a.UI.Pending.Peek())
	}
	// A second request while pending is ignored.
	a.SetNoise(profile.NoiseOff, profile.LevelCozy)
	if a.UI.State.Peek().Noise.Mode != profile.NoiseCancelling {
		t.Fatal("state changed while pending")
	}
	// Disconnect cancels the session; the completed write must be dropped.
	a.Disconnect()
	if a.UI.Phase.Peek() != PhaseIdle || a.UI.Page.Peek() != PageConnect {
		t.Fatalf("phase=%v page=%v after disconnect", a.UI.Phase.Peek(), a.UI.Page.Peek())
	}
	close(gate2)
	time.Sleep(30 * time.Millisecond)
	pump()
	if got := a.UI.State.Peek().Noise.Mode; got != 0 {
		t.Fatalf("stale write applied to state: mode %d", got)
	}
	if len(a.UI.Pending.Peek()) != 0 {
		t.Fatalf("pending after disconnect = %v", a.UI.Pending.Peek())
	}
}

func TestSyncRefreshesAndValidates(t *testing.T) {
	a, d, _ := connectedDemo(t)
	// Change the earbuds behind the app's back, then Sync.
	cl := client.New(d, demo.Device())
	if _, err := cl.SetNoise(context.Background(), profile.NoiseAwareness, profile.LevelCozy); err != nil {
		t.Fatal(err)
	}
	if a.UI.State.Peek().Noise.Mode != profile.NoiseCancelling {
		t.Fatal("test premise: app state should still be stale")
	}
	a.Sync()
	if got := a.UI.State.Peek().Noise; got.Mode != profile.NoiseAwareness || got.Level != profile.LevelCozy {
		t.Fatalf("noise after sync = %+v", got)
	}
	if len(a.UI.Pending.Peek()) != 0 {
		t.Errorf("sync left pending keys: %v", a.UI.Pending.Peek())
	}
	// Invalid controls leave state untouched.
	before := a.UI.State.Peek()
	a.SetSwitch(profile.SwitchID(9), true)
	a.SetGesture(profile.GestureSetting(9), 0)
	a.SetHoldCycle(profile.HoldANC)
	a.SetNoise(profile.NoiseMode(9), profile.LevelUltra)
	if a.UI.State.Peek() != before {
		t.Fatal("invalid inputs changed state")
	}
	if b := a.UI.Banner.Peek(); b.Tone != ToneWarning {
		t.Errorf("banner = %+v, want warning", b)
	}
}

func TestConnectFailures(t *testing.T) {
	// Dial failure on a live device.
	ft := &failingTransport{err: errors.New("radio is off")}
	a := New(transport.Runtime{Transport: ft}, Options{Inline: true, NoToasts: true, PollInterval: -1})
	a.clock = func() time.Time { return testClock }
	a.Connect(transport.Device{ID: "x", Name: "HONOR CHOICE Earbuds X8i", Address: "12:34:56:78:9A:BC"})
	if a.UI.Phase.Peek() != PhaseIdle || a.UI.ConnectingID.Peek() != "" {
		t.Fatalf("phase=%v connectingID=%q", a.UI.Phase.Peek(), a.UI.ConnectingID.Peek())
	}
	b := a.UI.Banner.Peek()
	if b.Tone != ToneError || b.Title != content.BannerConnectTitle {
		t.Fatalf("banner = %+v", b)
	}
	if a.UI.Device.Peek().ID != "" {
		t.Errorf("device set on failed connect: %+v", a.UI.Device.Peek())
	}

	// Unsupported platform error gets the dedicated message.
	ft.err = transport.ErrUnsupported
	a.Connect(transport.Device{ID: "x", Name: "HONOR CHOICE Earbuds X8i", Address: "12:34:56:78:9A:BC"})
	if b := a.UI.Banner.Peek(); b.Title != content.ConnectUnsupportedTitle {
		t.Errorf("unsupported banner = %+v", b)
	}

	// Demo disabled (nil Demo transport) does nothing.
	a2 := New(transport.Runtime{}, Options{Inline: true, NoToasts: true, PollInterval: -1})
	a2.ConnectDemo()
	if a2.UI.Phase.Peek() != PhaseIdle {
		t.Errorf("demo connect without demo transport changed phase: %v", a2.UI.Phase.Peek())
	}
}

type failingTransport struct{ err error }

func (f *failingTransport) Dial(context.Context, transport.Device) (transport.Link, error) {
	return nil, f.err
}

func TestNonLinkFailureShowsBannerAndKeepsState(t *testing.T) {
	rej := &rejectingWriteTransport{base: demo.New(demo.Options{})}
	a := New(transport.Runtime{Transport: rej}, Options{Inline: true, NoToasts: true, PollInterval: -1})
	a.clock = func() time.Time { return testClock }
	a.Connect(transport.Device{ID: "x", Name: "HONOR CHOICE Earbuds X8i", Address: "12:34:56:78:9A:BC"})
	if a.UI.Phase.Peek() != PhaseConnected {
		t.Fatalf("phase = %v banner=%+v", a.UI.Phase.Peek(), a.UI.Banner.Peek())
	}
	a.SetSwitch(profile.SwitchGameMode, true)
	if a.UI.State.Peek().Switches.GameMode {
		t.Fatal("rejected write changed state")
	}
	if b := a.UI.Banner.Peek(); b.Tone != ToneError || b.Title != content.BannerRejectedTitle {
		t.Fatalf("banner = %+v", b)
	}
	if a.UI.Phase.Peek() != PhaseConnected {
		t.Fatalf("rejection treated as link loss: phase = %v", a.UI.Phase.Peek())
	}
}

// rejectingWriteTransport delegates reads to a demo transport and answers
// property writes with error 100003.
type rejectingWriteTransport struct{ base *demo.Transport }

func (r *rejectingWriteTransport) Dial(ctx context.Context, dev transport.Device) (transport.Link, error) {
	inner, err := r.base.Dial(ctx, dev)
	if err != nil {
		return nil, err
	}
	return &rejectingLink{inner: inner}, nil
}

type rejectingLink struct {
	inner transport.Link
	reply []byte
	off   int
}

func (l *rejectingLink) Write(p []byte) error {
	if len(p) >= 6 && p[4] == 0x01 && p[5] == 0x39 {
		raw, err := protocol.Encode(protocol.NewFrame(protocol.OpPropertyWrite, protocol.MustTLV(protocol.TagResult, protocol.U32(protocol.ResultUnsupported))))
		if err != nil {
			return err
		}
		l.reply = raw
		return nil
	}
	return l.inner.Write(p)
}

func (l *rejectingLink) Read(p []byte) (int, error) {
	if l.reply != nil {
		if l.off >= len(l.reply) {
			return 0, io.EOF
		}
		n := copy(p, l.reply[l.off:])
		l.off += n
		return n, nil
	}
	return l.inner.Read(p)
}

func (l *rejectingLink) Close() error { return l.inner.Close() }

// faultyTransport wraps a demo transport and can make every Dial fail.
type faultyTransport struct {
	base *demo.Transport
	fail atomic.Bool
}

func (f *faultyTransport) Dial(ctx context.Context, dev transport.Device) (transport.Link, error) {
	if f.fail.Load() {
		return nil, errors.New("simulated link loss")
	}
	return f.base.Dial(ctx, dev)
}

func TestReconnectAfterLinkLost(t *testing.T) {
	base := demo.New(demo.Options{})
	ft := &faultyTransport{base: base}
	posts := make(chan func(), 256)
	a := New(transport.Runtime{Transport: ft, Demo: base, DemoDevice: demo.Device()}, Options{
		NoToasts:        true,
		PollInterval:    -1,
		ReconnectDelays: []time.Duration{2 * time.Millisecond},
	})
	a.clock = func() time.Time { return testClock }
	a.postFn = func(fn func()) { posts <- fn }
	pump := func() { pumpPosts(posts) }

	dev := transport.Device{ID: "dev1", Name: "HONOR CHOICE Earbuds X8i", Address: "12:34:56:78:9A:BC", Recommended: true}
	a.Connect(dev)
	waitFor(t, "connected", func() bool { return a.UI.Phase.Peek() == PhaseConnected }, pump)

	// Turn Game mode on and let the confirmation land.
	a.SetSwitch(profile.SwitchGameMode, true)
	waitFor(t, "game mode on", func() bool {
		return a.UI.State.Peek().Switches.GameMode && !a.UI.Pending.Peek()[SwitchPendingKey(profile.SwitchGameMode)]
	}, pump)

	// Drop the link, then sync: the failure must enter reconnecting.
	ft.fail.Store(true)
	a.Sync()
	waitFor(t, "reconnecting", func() bool { return a.UI.Phase.Peek() == PhaseReconnecting }, pump)
	if b := a.UI.Banner.Peek(); b.Title != content.BannerReconnecting || b.Tone != ToneWarning {
		t.Fatalf("reconnecting banner = %+v", b)
	}
	if len(a.UI.Pending.Peek()) != 0 {
		t.Fatalf("pending not cleared on link loss: %v", a.UI.Pending.Peek())
	}
	// Controls are paused while reconnecting.
	a.SetNoise(profile.NoiseAwareness, profile.LevelCozy)
	if a.UI.State.Peek().Noise.Mode != profile.NoiseCancelling {
		t.Fatal("control acted while reconnecting")
	}
	waitFor(t, "failed reconnect attempt counted", func() bool { return a.UI.ReconnectAttempt.Peek() >= 1 }, pump)

	// While the app is offline Game mode turns itself off on the earbuds
	// (as the official description warns); the app and earbuds disagree now.
	if _, err := client.New(base, dev).SetSwitch(context.Background(), profile.SwitchGameMode, false); err != nil {
		t.Fatalf("out-of-band change: %v", err)
	}
	if !a.UI.State.Peek().Switches.GameMode {
		t.Fatal("test premise: app state should still show game mode on")
	}

	// Bring the link back: the retry loop reconnects and re-reads everything.
	ft.fail.Store(false)
	waitFor(t, "reconnected", func() bool { return a.UI.Phase.Peek() == PhaseConnected }, pump)
	if a.UI.State.Peek().Switches.GameMode {
		t.Fatal("game mode was not re-read after reconnect")
	}
	if b := a.UI.Banner.Peek(); b.Title != content.BannerReconnected || b.Tone != ToneSuccess {
		t.Fatalf("reconnected banner = %+v", b)
	}
	if a.UI.ReconnectAttempt.Peek() != 0 || len(a.UI.Pending.Peek()) != 0 {
		t.Fatalf("attempt=%d pending=%v", a.UI.ReconnectAttempt.Peek(), a.UI.Pending.Peek())
	}
}

func TestPollTickSkipsPendingAndDisconnected(t *testing.T) {
	d := demo.New(demo.Options{})
	ct := &countingTransport{base: d}
	a := New(transport.Runtime{Demo: ct, DemoDevice: demo.Device()}, Options{Inline: true, NoToasts: true, PollInterval: -1})
	a.clock = func() time.Time { return testClock }
	a.pollTick() // disconnected: no traffic
	if ct.dials.Load() != 0 {
		t.Fatalf("poll ran while disconnected: %d dials", ct.dials.Load())
	}
	a.ConnectDemo()
	base := ct.dials.Load()
	a.setPending(KeyNoise, true)
	a.pollTick() // pending: skipped
	if ct.dials.Load() != base {
		t.Fatalf("poll ran while a control was pending: %d extra dials", ct.dials.Load()-base)
	}
	a.setPending(KeyNoise, false)
	a.pollTick() // idle: runs a quiet refresh
	if ct.dials.Load() == base {
		t.Fatal("poll did not run while idle")
	}
	if a.UI.Pending.Peek()[KeySync] {
		t.Error("quiet poll showed the sync spinner")
	}
}

func TestDisconnectAndPageGuards(t *testing.T) {
	a, _, _ := connectedDemo(t)
	a.SetPage(PageSettings)
	if a.UI.Page.Peek() != PageSettings {
		t.Fatalf("page = %v, want settings", a.UI.Page.Peek())
	}
	a.SetPage(PageConnect)
	if a.UI.Page.Peek() != PageSettings {
		t.Fatalf("SetPage allowed PageConnect while connected: %v", a.UI.Page.Peek())
	}
	a.SetShortcutTab(1)
	if a.UI.ShortcutTab.Peek() != 1 {
		t.Fatalf("shortcut tab = %d", a.UI.ShortcutTab.Peek())
	}
	a.SetShortcutTab(5)
	if a.UI.ShortcutTab.Peek() != 1 {
		t.Fatalf("invalid tab changed: %d", a.UI.ShortcutTab.Peek())
	}
	a.setBanner(ToneError, "x", "y")
	a.DismissBanner()
	if a.UI.Banner.Peek().Title != "" {
		t.Fatal("banner not dismissed")
	}
	a.Disconnect()
	if a.UI.Phase.Peek() != PhaseIdle || a.UI.Page.Peek() != PageConnect || a.UI.Mode.Peek() != ModeNone {
		t.Fatalf("after disconnect: phase=%v page=%v mode=%v", a.UI.Phase.Peek(), a.UI.Page.Peek(), a.UI.Mode.Peek())
	}
	if a.UI.State.Peek() != (earbuds.State{}) {
		t.Fatalf("state not cleared: %+v", a.UI.State.Peek())
	}
	a.SetPage(PageHome)
	if a.UI.Page.Peek() != PageConnect {
		t.Fatal("SetPage worked while disconnected")
	}
	if PageForNav(0) != PageHome || PageForNav(3) != PageSettings || PageForNav(9) != PageHome || PageForNav(-1) != PageHome {
		t.Fatal("PageForNav mapping wrong")
	}
	if PageHome.NavIndex() != 0 || PageSettings.NavIndex() != 3 || PageConnect.NavIndex() != -1 {
		t.Fatal("NavIndex mapping wrong")
	}
	if SwitchPendingKey(profile.SwitchGameMode) != KeyGame || GesturePendingKey(profile.GestureTap2Left) != "gesture:tap2-left" || RingPendingKey(earbuds.SideRight) != "ring:right" {
		t.Fatal("pending key mapping wrong")
	}
}
