// Package app owns the application state and the controller that talks to
// the earbuds. Screens read its signals and call its methods; all Bluetooth
// work runs off the UI thread and publishes results through Context.Post.
package app

import (
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"

	"budsdeck/internal/client"
	"budsdeck/internal/earbuds"
	"budsdeck/internal/profile"
	"budsdeck/internal/transport"
)

// Page is the visible screen.
type Page int

const (
	PageConnect Page = iota
	PageHome
	PageFind
	PageShortcuts
	PageSettings
)

// NavIndex returns the sidebar index (0..3) or -1 for the connect screen.
func (p Page) NavIndex() int {
	if p >= PageHome && p <= PageSettings {
		return int(p - PageHome)
	}
	return -1
}

// PageForNav converts a sidebar index to its page.
func PageForNav(i int) Page {
	if i < 0 || i > 3 {
		return PageHome
	}
	return PageHome + Page(i)
}

// Mode says whether the connected device is real hardware or the simulator.
type Mode int

const (
	ModeNone Mode = iota
	ModeLive
	ModeDemo
)

// Phase is the connection lifecycle state.
type Phase int

const (
	PhaseIdle Phase = iota
	PhaseConnecting
	PhaseConnected
	PhaseReconnecting
)

// BannerTone selects the colors and icon of the inline banner.
type BannerTone int

const (
	ToneInfo BannerTone = iota
	ToneSuccess
	ToneWarning
	ToneError
)

// Banner is the inline notice shown under the page header.
type Banner struct {
	Tone   BannerTone
	Title  string
	Detail string
}

// Pending keys identify controls with an operation in flight.
const (
	KeyNoise    = "noise"
	KeyLevel    = "level"
	KeySpatial  = "switch:" + "spatial"
	KeyBass     = "switch:" + "dynamic-bass"
	KeyGame     = "switch:" + "game-mode"
	KeyAdaptive = "switch:" + "adaptive-anc"
	KeyDual     = "dual"
	KeyHold     = "hold"
	KeySync     = "sync"
)

// SwitchPendingKey returns the pending key for a switch.
func SwitchPendingKey(id profile.SwitchID) string { return "switch:" + id.Name() }

// GesturePendingKey returns the pending key for a shortcut setting.
func GesturePendingKey(g profile.GestureSetting) string { return "gesture:" + g.Name() }

// RingPendingKey returns the pending key for one side's ring button.
func RingPendingKey(side earbuds.Side) string { return "ring:" + side.Name() }

// UI holds every signal the views bind to. It is created once per app.
type UI struct {
	Page             *ui.Signal[Page]
	Phase            *ui.Signal[Phase]
	Mode             *ui.Signal[Mode]
	Device           *ui.Signal[transport.Device]
	Devices          *ui.Signal[[]transport.Device]
	Scanning         *ui.Signal[bool]
	ScanError        *ui.Signal[string]
	ConnectingID     *ui.Signal[string]
	State            *ui.Signal[earbuds.State]
	SyncedAt         *ui.Signal[time.Time]
	Pending          *ui.Signal[map[string]bool]
	Banner           *ui.Signal[Banner]
	ShortcutTab      *ui.Signal[int]
	ReconnectAttempt *ui.Signal[int]
	// ShowAllDevices expands non-X8i paired devices on the connect screen.
	ShowAllDevices *ui.Signal[bool]
}

// NewUI creates the signal set in its idle state.
func NewUI() *UI {
	return &UI{
		Page:             ui.NewSignal(PageConnect),
		Phase:            ui.NewSignal(PhaseIdle),
		Mode:             ui.NewSignal(ModeNone),
		Device:           ui.NewSignal(transport.Device{}),
		Devices:          ui.NewSignalFunc([]transport.Device(nil), slices.Equal),
		Scanning:         ui.NewSignal(false),
		ScanError:        ui.NewSignal(""),
		ConnectingID:     ui.NewSignal(""),
		State:            ui.NewSignal(earbuds.State{}),
		SyncedAt:         ui.NewSignal(time.Time{}),
		Pending:          ui.NewSignalFunc(map[string]bool{}, maps.Equal),
		Banner:           ui.NewSignal(Banner{}),
		ShortcutTab:      ui.NewSignal(0),
		ReconnectAttempt: ui.NewSignal(0),
		ShowAllDevices:   ui.NewSignal(false),
	}
}

// Options configures an App. The zero value is production settings.
type Options struct {
	// Inline runs operations synchronously on the caller's thread and posts
	// directly. Tests use it for deterministic UI runs; the real app leaves
	// it false so Bluetooth work runs in goroutines.
	Inline bool
	// NoToasts suppresses context toasts (useful in headless tests).
	NoToasts bool
	// PollInterval is how often a quiet refresh runs while connected.
	// Zero means 25 seconds; a negative value disables polling.
	PollInterval time.Duration
	// ReconnectDelays are the waits between reconnect attempts. Zero takes
	// the defaults (2s, 4s, 8s, 15s, 30s, then 30s).
	ReconnectDelays []time.Duration
	// NoAutoConnect turns off opening the session automatically when a scan
	// finds the supported earbuds already connected. The zero value keeps
	// auto-connect on; tests of the manual connect screen set it.
	NoAutoConnect bool
}

// App is the controller and model shared by every screen.
type App struct {
	UI   *UI
	rt   transport.Runtime
	opts Options

	clock  func() time.Time
	postFn func(func())
	notify func(ui.Toast)

	booted bool
	// autoArmed is set at launch and cleared by Disconnect: it lets a scan
	// open already-connected earbuds by itself until the user leaves them.
	autoArmed bool

	sessMu     sync.Mutex
	gen        int
	client     *client.Client
	mode       Mode
	device     transport.Device
	sessCancel func()
	opMu       sync.Mutex // serialises whole conversations, including quiet refresh
}

// New creates an app with the given runtime and options.
func New(rt transport.Runtime, opts Options) *App {
	return &App{
		UI:        NewUI(),
		rt:        rt,
		opts:      opts,
		clock:     time.Now,
		autoArmed: !opts.NoAutoConnect,
	}
}

var defaultReconnectDelays = []time.Duration{
	2 * time.Second, 4 * time.Second, 8 * time.Second, 15 * time.Second, 30 * time.Second,
}

func (a *App) reconnectDelays() []time.Duration {
	if len(a.opts.ReconnectDelays) > 0 {
		return a.opts.ReconnectDelays
	}
	return defaultReconnectDelays
}

func (a *App) pollInterval() time.Duration {
	if a.opts.PollInterval == 0 {
		return 25 * time.Second
	}
	return a.opts.PollInterval
}

// now reads the window clock when attached (the tester's virtual clock in
// tests) and the wall clock otherwise.
func (a *App) now() time.Time {
	if a.clock != nil {
		return a.clock()
	}
	return time.Now()
}

// run executes work off the UI thread in production and inline in tests.
func (a *App) run(fn func()) {
	if a.opts.Inline {
		fn()
		return
	}
	go fn()
}

// post delivers a state change to the UI thread. A nil postFn applies changes
// immediately, which unit tests use; production installs Context.Post.
func (a *App) post(fn func()) {
	if a.postFn == nil {
		fn()
		return
	}
	a.postFn(fn)
}
