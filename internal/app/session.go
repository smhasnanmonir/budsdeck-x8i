package app

import (
	"context"
	"errors"
	"time"

	"budsdeck/internal/client"
	"budsdeck/internal/content"
	"budsdeck/internal/earbuds"
	"budsdeck/internal/transport"
)

// Connect opens a session to dev, reads every supported value, and switches
// to Home once the earbuds answered. A failed connect leaves the user on the
// connect screen with an explanatory banner.
func (a *App) Connect(dev transport.Device) {
	if a.UI.Phase.Peek() == PhaseConnecting {
		return
	}
	a.resetSession()
	gen := a.nextGen()
	sessCtx, sessCancel := context.WithCancel(context.Background())
	a.registerCancel(gen, sessCancel)

	dialer := a.rt.Transport
	mode := ModeLive
	if dev.Demo {
		dialer = a.rt.Demo
		mode = ModeDemo
	}
	a.UI.Phase.Set(PhaseConnecting)
	a.UI.ConnectingID.Set(dev.ID)
	a.UI.ReconnectAttempt.Set(0)
	a.clearPending()
	a.setBanner(ToneInfo, "", "")
	if dialer == nil {
		sessCancel()
		a.UI.Phase.Set(PhaseIdle)
		a.UI.ConnectingID.Set("")
		a.setBanner(ToneError, content.ConnectUnsupportedTitle, content.ConnectUnsupportedBody)
		return
	}

	a.run(func() {
		cl := client.New(dialer, dev)
		ctx, cancel := context.WithTimeout(sessCtx, 25*time.Second)
		state, err := cl.ReadAll(ctx)
		cancel()
		a.post(func() {
			if gen != a.currentGen() {
				sessCancel()
				return
			}
			if err != nil {
				sessCancel()
				a.UI.Phase.Set(PhaseIdle)
				a.UI.ConnectingID.Set("")
				a.UI.Device.Set(transport.Device{})
				a.UI.Mode.Set(ModeNone)
				ec := connectErrorCopy(err)
				a.setBanner(ToneError, ec.Title, ec.Detail)
				return
			}
			a.setSession(gen, cl, dev, mode, sessCancel)
			a.UI.State.Set(state)
			a.UI.SyncedAt.Set(a.now())
			a.UI.Device.Set(dev)
			a.UI.Mode.Set(mode)
			a.UI.Phase.Set(PhaseConnected)
			a.UI.Page.Set(PageHome)
			a.UI.ConnectingID.Set("")
			a.UI.ReconnectAttempt.Set(0)
			a.clearPending()
			if mode == ModeDemo {
				a.toast(content.ConnectDemoReady, content.ConnectDemoReadyBody, "")
			} else {
				a.toast(content.ConnectLiveReady, content.ConnectLiveReadyBody, "")
			}
		})
	})
}

// ConnectDemo opens the built-in simulator.
func (a *App) ConnectDemo() {
	if a.rt.Demo == nil {
		return
	}
	dev := a.rt.DemoDevice
	if dev.ID == "" {
		dev = transport.Device{ID: "demo:x8i", Name: content.DeviceName + " · Demo", Demo: true, Recommended: true}
	}
	a.Connect(dev)
}

func connectErrorCopy(err error) content.ErrorCopy {
	if errors.Is(err, transport.ErrUnsupported) {
		return content.ErrorCopy{Title: content.ConnectUnsupportedTitle, Detail: content.ConnectUnsupportedBody}
	}
	if client.IsLinkFailure(err) {
		return content.ErrorCopy{
			Title:  content.BannerConnectTitle,
			Detail: content.BannerConnectConflict + " " + content.ReconnectHint,
		}
	}
	return content.DescribeError(err)
}

// Disconnect closes the session, cancels in-flight work and returns to the
// connect screen. The paired device list is kept so no rescan is required,
// and later scans stay on the list so the user can pick another device
// instead of being pulled back into the one they just left.
func (a *App) Disconnect() {
	a.autoArmed = false
	a.resetSession()
	a.UI.Phase.Set(PhaseIdle)
	a.UI.Mode.Set(ModeNone)
	a.UI.Device.Set(transport.Device{})
	a.UI.Page.Set(PageConnect)
	a.UI.ConnectingID.Set("")
	a.UI.ReconnectAttempt.Set(0)
	a.clearPending()
	a.setBanner(ToneInfo, "", "")
	a.UI.State.Set(earbuds.State{})
	a.UI.SyncedAt.Set(time.Time{})
}

// Sync re-reads every value on demand.
func (a *App) Sync() { a.refresh(true) }

// refresh re-reads all values. Manual syncs show the sync spinner and toast;
// quiet polls stay invisible unless they fail.
func (a *App) refresh(manual bool) {
	if !a.connected() {
		return
	}
	if manual && a.UI.Pending.Peek()[KeySync] {
		return
	}
	gen, cl := a.session()
	if cl == nil {
		return
	}
	if manual {
		a.setPending(KeySync, true)
	}
	a.run(func() {
		a.opMu.Lock()
		ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
		state, err := cl.ReadAll(ctx)
		cancel()
		a.opMu.Unlock()
		a.post(func() {
			if gen != a.currentGen() {
				return
			}
			if manual {
				a.setPending(KeySync, false)
			}
			if err != nil {
				if manual && !client.IsLinkFailure(err) {
					a.setBanner(ToneError, content.BannerSyncTitle, content.BannerSyncBody)
				}
				if client.IsLinkFailure(err) {
					a.handleLinkLost()
				}
				return
			}
			a.UI.State.Set(state)
			a.UI.SyncedAt.Set(a.now())
			if manual {
				if t := a.UI.Banner.Peek().Tone; err == nil && (t == ToneError || t == ToneWarning) {
					a.setBanner(ToneInfo, "", "")
				}
				a.toast(content.SyncToastTitle, content.SyncToastBody, "")
			}
		})
	})
}

// handleLinkLost enters the reconnecting phase and starts the retry loop.
// It runs on the UI thread.
func (a *App) handleLinkLost() {
	if a.UI.Phase.Peek() != PhaseConnected {
		return
	}
	gen, cl := a.session()
	if cl == nil {
		return
	}
	a.UI.Phase.Set(PhaseReconnecting)
	a.UI.ReconnectAttempt.Set(0)
	a.clearPending()
	a.setBanner(ToneWarning, content.BannerReconnecting, content.BannerReconnectingBody)
	go a.reconnectLoop(gen, cl)
}

// reconnectLoop retries ReadAll with growing delays until it succeeds or the
// session generation changes (disconnect, new connect, or app change).
func (a *App) reconnectLoop(gen int, cl *client.Client) {
	delays := a.reconnectDelays()
	for attempt := 0; ; attempt++ {
		wait := delays[min(attempt, len(delays)-1)]
		time.Sleep(wait)
		if gen != a.currentGen() {
			return
		}
		a.opMu.Lock()
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		state, err := cl.ReadAll(ctx)
		cancel()
		a.opMu.Unlock()
		if gen != a.currentGen() {
			return
		}
		if err != nil {
			n := attempt + 1
			a.post(func() {
				if gen == a.currentGen() {
					a.UI.ReconnectAttempt.Set(n)
				}
			})
			continue
		}
		a.post(func() {
			if gen != a.currentGen() {
				return
			}
			a.UI.State.Set(state)
			a.UI.SyncedAt.Set(a.now())
			a.UI.ReconnectAttempt.Set(0)
			a.clearPending()
			a.UI.Phase.Set(PhaseConnected)
			a.setBanner(ToneSuccess, content.BannerReconnected, content.BannerReconnectedBody)
			a.toast(content.ReconnectedToastTitle, content.ReconnectedToastBody, "")
		})
		return
	}
}
