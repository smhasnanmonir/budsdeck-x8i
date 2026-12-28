package flow

import (
	"context"
	"io"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"budsdeck/internal/app"
	"budsdeck/internal/protocol"
	"budsdeck/internal/transport"
	"budsdeck/internal/transport/demo"
)

var (
	uiTestNow  = time.Date(2026, 12, 28, 14, 42, 0, 0, time.UTC)
	uiTitleBar = ui.TitleBar{Height: 32, Bottom: 32, Right: 138}
)

type uiHarness struct {
	app      *app.App
	demo     *demo.Transport
	discover *int
}

// newUIApp builds an inline app with three paired devices and the demo
// simulator. live overrides the transport used for non-demo devices.
func newUIApp(t *testing.T, live transport.Transport, opts app.Options) (*app.App, *demo.Transport) {
	t.Helper()
	d := demo.New(demo.Options{})
	if live == nil {
		live = &noopDialer{}
	}
	opts.Inline = true
	// The harness X8i entry is marked connected; keep the connect screen up
	// unless a test asks for auto-connect, so manual-connect flows stay explicit.
	opts.NoAutoConnect = true
	if opts.PollInterval == 0 {
		opts.PollInterval = -1
	}
	rt := transport.Runtime{
		Discover: func(ctx context.Context) ([]transport.Device, error) {
			return []transport.Device{
				{ID: "12:34:56:78:9A:BC", Name: "HONOR CHOICE Earbuds X8i", Address: "12:34:56:78:9A:BC", Paired: true, Connected: true, Recommended: true},
				{ID: "11:22:33:44:55:66", Name: "Work Headphones", Address: "11:22:33:44:55:66", Paired: true},
			}, nil
		},
		Transport:  live,
		Demo:       d,
		DemoDevice: demo.Device(),
	}
	return app.New(rt, opts), d
}

type noopDialer struct{}

func (*noopDialer) Dial(context.Context, transport.Device) (transport.Link, error) {
	return nil, transport.ErrUnsupported
}

// mount starts the tester, simulates the hidden title bar and fires Boot.
func mount(t *testing.T, a *app.App, dark bool) *ui.Tester {
	t.Helper()
	tt := ui.NewTesterWith(View(a), 1240, 840, ui.TesterOptions{Now: uiTestNow, Dark: dark})
	t.Cleanup(tt.Close)
	tt.SetTitleBar(uiTitleBar)
	tt.Advance(20 * time.Millisecond)
	return tt
}

func mountDemo(t *testing.T, a *app.App) *ui.Tester {
	t.Helper()
	tt := mount(t, a, false)
	if err := tt.Click("Open demo"); err != nil {
		t.Fatalf("click Open demo: %v", err)
	}
	tt.Frame()
	if a.UI.Phase.Peek() != app.PhaseConnected || a.UI.Page.Peek() != app.PageHome {
		t.Fatalf("demo did not open Home: phase=%v page=%v banner=%+v", a.UI.Phase.Peek(), a.UI.Page.Peek(), a.UI.Banner.Peek())
	}
	return tt
}

func noUntracked(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked signal reads: %v", u)
	}
	if w := tt.OwnedWrites(); len(w) > 0 {
		t.Errorf("signal writes inside a binding/memo: %v", w)
	}
	if d := tt.DisposedMemos(); len(d) > 0 {
		t.Errorf("disposed memos used: %v", d)
	}
}

var _ = uiTestNow

// stubbornTransport acks property writes as success but never applies them,
// modelling earbuds that never confirm a change on read-back.
type stubbornTransport struct{ base *demo.Transport }

func (s *stubbornTransport) Dial(ctx context.Context, dev transport.Device) (transport.Link, error) {
	inner, err := s.base.Dial(ctx, dev)
	if err != nil {
		return nil, err
	}
	return &overlayLink{inner: inner, write: func(p []byte, l *overlayLink) (bool, error) {
		if len(p) >= 6 && p[4] == 0x01 && p[5] == 0x39 {
			raw, err := protocol.Encode(protocol.NewFrame(protocol.OpPropertyWrite, protocol.MustTLV(protocol.TagResult, protocol.U32(protocol.ResultOK))))
			if err != nil {
				return true, err
			}
			l.reply, l.off = raw, 0
			return true, nil
		}
		return false, nil
	}}, nil
}

// zeroBatteryTransport reports left=0%, right=60%, case=80% on battery reads.
type zeroBatteryTransport struct{ base *demo.Transport }

func (z *zeroBatteryTransport) Dial(ctx context.Context, dev transport.Device) (transport.Link, error) {
	inner, err := z.base.Dial(ctx, dev)
	if err != nil {
		return nil, err
	}
	return &overlayLink{inner: inner, write: func(p []byte, l *overlayLink) (bool, error) {
		if len(p) >= 6 && p[4] == 0x01 && p[5] == 0x08 {
			payload := append(protocol.MustTLV(1, []byte{0}), protocol.MustTLV(2, []byte{0, 60, 80})...)
			payload = append(payload, protocol.MustTLV(3, []byte{0, 0, 0})...)
			raw, err := protocol.Encode(protocol.NewFrame(protocol.OpBattery, payload))
			if err != nil {
				return true, err
			}
			l.reply, l.off = raw, 0
			return true, nil
		}
		return false, nil
	}}, nil
}

// overlayLink intercepts selected requests and delegates the rest.
type overlayLink struct {
	inner transport.Link
	write func(p []byte, l *overlayLink) (bool, error)
	reply []byte
	off   int
}

func (l *overlayLink) Write(p []byte) error {
	handled, err := l.write(p, l)
	if err != nil {
		return err
	}
	if handled {
		return nil
	}
	return l.inner.Write(p)
}

func (l *overlayLink) Read(p []byte) (int, error) {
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

func (l *overlayLink) Close() error { return l.inner.Close() }
