package app

import (
	"context"
	"maps"
	"time"

	"github.com/egoist/mygo/ui"

	"budsdeck/internal/client"
	"budsdeck/internal/content"
	"budsdeck/internal/earbuds"
	"budsdeck/internal/transport"
)

// Attach connects the app to a window's services. The root view calls it once
// at mount. Tests using Inline keep direct posting.
func (a *App) Attach(c *ui.Context) {
	a.clock = c.Now
	if !a.opts.Inline {
		a.postFn = c.Post
	}
	if !a.opts.NoToasts {
		a.notify = func(t ui.Toast) { c.AddToast(t) }
	}
	if a.pollInterval() > 0 {
		a.schedulePoll(c)
	}
}

func (a *App) schedulePoll(c *ui.Context) {
	interval := a.pollInterval()
	if interval <= 0 {
		return
	}
	c.After(interval, func() {
		a.pollTick()
		a.schedulePoll(c)
	})
}

// pollTick runs a quiet refresh when the app is connected and idle. It never
// steals a pending indicator from a user action.
func (a *App) pollTick() {
	if a.UI.Phase.Peek() != PhaseConnected {
		return
	}
	if len(a.UI.Pending.Peek()) > 0 {
		return
	}
	a.refresh(false)
}

// Boot runs once after the window opens: it lists paired devices and, when
// the supported earbuds are already connected to Windows, opens the session
// straight away instead of waiting on the connect screen.
func (a *App) Boot() {
	if a.booted {
		return
	}
	a.booted = true
	a.ScanDevices()
}

// ScanDevices lists paired Bluetooth devices through the runtime. When the
// scan finds the supported earbuds already connected, the session opens
// automatically; after "Change device" the user picks a device explicitly.
func (a *App) ScanDevices() {
	if a.UI.Scanning.Peek() {
		return
	}
	a.UI.Scanning.Set(true)
	a.UI.ScanError.Set("")
	a.run(func() {
		var (
			devs []transport.Device
			err  error
		)
		if a.rt.Discover != nil {
			ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
			devs, err = a.rt.Discover(ctx)
			cancel()
		} else {
			devs = nil
		}
		if err == nil {
			transport.SortDevices(devs)
		}
		a.post(func() {
			a.UI.Scanning.Set(false)
			if err != nil {
				a.UI.ScanError.Set(err.Error())
				return
			}
			a.UI.Devices.Set(devs)
			a.autoConnect(devs)
		})
	})
}

// autoConnect opens a session for the first supported earbuds that Windows
// reports as already connected. It runs on the UI thread after a scan, only
// while the connect screen is idle and the user has not just chosen to change
// device. A failed automatic attempt leaves the list and the error banner on
// screen, so the Connect button still works for a retry.
func (a *App) autoConnect(devs []transport.Device) {
	if !a.autoArmed {
		return
	}
	if a.UI.Phase.Peek() != PhaseIdle || a.UI.ConnectingID.Peek() != "" {
		return
	}
	for _, d := range devs {
		if d.Demo || !d.Recommended || !d.Connected {
			continue
		}
		a.Connect(d)
		return
	}
}

// --- session bookkeeping ----------------------------------------------------

func (a *App) nextGen() int {
	a.sessMu.Lock()
	defer a.sessMu.Unlock()
	a.gen++
	return a.gen
}

func (a *App) currentGen() int {
	a.sessMu.Lock()
	defer a.sessMu.Unlock()
	return a.gen
}

// registerCancel stores the cancel function for the in-flight connection of
// gen, or cancels it immediately if that generation is already stale.
func (a *App) registerCancel(gen int, cancel func()) {
	a.sessMu.Lock()
	if gen != a.gen {
		a.sessMu.Unlock()
		cancel()
		return
	}
	a.sessCancel = cancel
	a.sessMu.Unlock()
}

func (a *App) setSession(gen int, cl *client.Client, dev transport.Device, mode Mode, cancel func()) {
	a.sessMu.Lock()
	defer a.sessMu.Unlock()
	if gen != a.gen {
		cancel()
		return
	}
	a.client = cl
	a.device = dev
	a.mode = mode
	a.sessCancel = cancel
}

func (a *App) session() (int, *client.Client) {
	a.sessMu.Lock()
	defer a.sessMu.Unlock()
	return a.gen, a.client
}

// resetSession invalidates the current generation, cancels in-flight work and
// forgets the active client.
func (a *App) resetSession() {
	a.sessMu.Lock()
	a.gen++
	cancel := a.sessCancel
	a.sessCancel = nil
	a.client = nil
	a.mode = ModeNone
	a.sessMu.Unlock()
	if cancel != nil {
		cancel()
	}
}

func (a *App) connected() bool { return a.UI.Phase.Peek() == PhaseConnected }

// --- pending, banner, toast helpers ----------------------------------------

func (a *App) setPending(key string, on bool) {
	next := maps.Clone(a.UI.Pending.Peek())
	if next == nil {
		next = map[string]bool{}
	}
	if on {
		next[key] = true
	} else {
		delete(next, key)
	}
	a.UI.Pending.Set(next)
}

func (a *App) clearPending() {
	a.UI.Pending.Set(map[string]bool{})
}

func (a *App) setBanner(tone BannerTone, title, detail string) {
	a.UI.Banner.Set(Banner{Tone: tone, Title: title, Detail: detail})
}

// DismissBanner hides the inline notice.
func (a *App) DismissBanner() { a.UI.Banner.Set(Banner{}) }

// SetPage switches to a main screen. It does nothing while disconnected.
func (a *App) SetPage(p Page) {
	if !a.connected() {
		return
	}
	if p < PageHome || p > PageSettings {
		return
	}
	a.UI.Page.Set(p)
}

// SetShortcutTab selects the Tap (0) or Press and hold (1) tab.
func (a *App) SetShortcutTab(i int) {
	if i != 0 && i != 1 {
		return
	}
	a.UI.ShortcutTab.Set(i)
}

func (a *App) toast(title, detail, typ string) {
	if a.notify == nil {
		return
	}
	a.notify(ui.Toast{ID: "budsdeck-feedback", Title: title, Description: detail, Type: typ})
}

// --- confirmed state helpers ------------------------------------------------

// applyState mutates the confirmed snapshot and stamps the sync time.
func (a *App) applyState(apply func(*earbuds.State)) {
	st := a.UI.State.Peek()
	apply(&st)
	a.UI.State.Set(st)
	a.UI.SyncedAt.Set(a.now())
}

// validationBanner shows a pre-flight validation failure without touching
// the transport.
func (a *App) validationBanner(err error, tone BannerTone) {
	ec := content.DescribeError(err)
	a.setBanner(tone, ec.Title, ec.Detail)
}
