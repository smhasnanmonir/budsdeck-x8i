package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"budsdeck/internal/client"
	"budsdeck/internal/content"
	"budsdeck/internal/earbuds"
	"budsdeck/internal/profile"
)

// startAction runs one confirmed write off the UI thread, updates only the
// parts of the state the earbuds confirmed, and routes failures to a banner
// or to the reconnect loop.
func (a *App) startAction(
	key string,
	work func(ctx context.Context, cl *client.Client) (apply func(*earbuds.State), toast string, err error),
) {
	if !a.connected() {
		return
	}
	if key != "" && a.UI.Pending.Peek()[key] {
		return
	}
	gen, cl := a.session()
	if cl == nil {
		return
	}
	if key != "" {
		a.setPending(key, true)
	}
	a.run(func() {
		a.opMu.Lock()
		ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
		apply, toast, err := work(ctx, cl)
		cancel()
		a.opMu.Unlock()
		a.post(func() {
			if gen != a.currentGen() {
				return
			}
			if key != "" {
				a.setPending(key, false)
			}
			if err != nil {
				if client.IsLinkFailure(err) {
					a.handleLinkLost()
					return
				}
				tone := ToneError
				var notConfirmed *client.NotConfirmedError
				if errors.As(err, &notConfirmed) {
					tone = ToneWarning
				}
				ec := content.DescribeError(err)
				a.setBanner(tone, ec.Title, ec.Detail)
				return
			}
			if apply != nil {
				a.applyState(apply)
			}
			if t := a.UI.Banner.Peek().Tone; t == ToneError || t == ToneWarning {
				a.setBanner(ToneInfo, "", "")
			}
			if toast != "" {
				a.toast(toast, "", "")
			}
		})
	})
}

// SetNoise changes the noise control mode and ANC depth together, as the
// earbuds require, then updates state from the confirmed read-back.
func (a *App) SetNoise(mode profile.NoiseMode, level profile.ANCLevel) {
	if err := profile.ValidateNoise(mode, level); err != nil {
		a.validationBanner(err, ToneWarning)
		return
	}
	cur := a.UI.State.Peek().Noise
	if cur.Mode == mode && cur.Level == level {
		return
	}
	a.startAction(KeyNoise, func(ctx context.Context, cl *client.Client) (func(*earbuds.State), string, error) {
		got, err := cl.SetNoise(ctx, mode, level)
		if err != nil {
			return nil, "", err
		}
		return func(s *earbuds.State) { s.Noise = got }, content.NoiseToast(got), nil
	})
}

// SetSwitch toggles one sound setting. Mutex rules are checked before any
// traffic and again by the client after reading the device's switches.
func (a *App) SetSwitch(id profile.SwitchID, on bool) {
	if !id.Valid() {
		a.validationBanner(fmt.Errorf("unknown switch %d", uint8(id)), ToneWarning)
		return
	}
	cur := a.UI.State.Peek().Switches
	if err := profile.ValidateSwitchChange(cur, id, on); err != nil {
		a.validationBanner(err, ToneWarning)
		return
	}
	if cur.On(id) == on {
		return
	}
	a.startAction(SwitchPendingKey(id), func(ctx context.Context, cl *client.Client) (func(*earbuds.State), string, error) {
		got, err := cl.SetSwitch(ctx, id, on)
		if err != nil {
			return nil, "", err
		}
		return func(s *earbuds.State) { s.Switches = got }, content.SwitchToast(id, on), nil
	})
}

// SetGesture changes one shortcut and updates from the confirmed batch read.
func (a *App) SetGesture(g profile.GestureSetting, value uint32) {
	if err := profile.ValidateGesture(g, value); err != nil {
		a.validationBanner(err, ToneWarning)
		return
	}
	if a.UI.State.Peek().Gestures.Value(g) == value {
		return
	}
	a.startAction(GesturePendingKey(g), func(ctx context.Context, cl *client.Client) (func(*earbuds.State), string, error) {
		got, err := cl.SetGesture(ctx, g, value)
		if err != nil {
			return nil, "", err
		}
		return func(s *earbuds.State) { s.Gestures = got }, content.GestureToast(g, value), nil
	})
}

// SetHoldCycle changes the press-and-hold noise cycle. Invalid combinations
// (fewer than two modes) are refused before any traffic.
func (a *App) SetHoldCycle(bits profile.HoldModes) {
	if err := profile.ValidateHoldCycle(bits); err != nil {
		a.validationBanner(err, ToneWarning)
		return
	}
	if a.UI.State.Peek().Hold == bits {
		return
	}
	a.startAction(KeyHold, func(ctx context.Context, cl *client.Client) (func(*earbuds.State), string, error) {
		got, err := cl.SetHoldCycle(ctx, bits)
		if err != nil {
			return nil, "", err
		}
		return func(s *earbuds.State) { s.Hold = got }, content.HoldCycleToast(got), nil
	})
}

// ToggleHoldMode flips one mode in the hold cycle. A toggle that would leave
// a single mode is refused and explained.
func (a *App) ToggleHoldMode(mode profile.HoldModes) {
	cur := a.UI.State.Peek().Hold
	next, err := cur.Toggle(mode)
	if err != nil {
		a.setBanner(ToneWarning, content.ShortcutsTitle, content.ShortcutsHoldModesBlockedHint)
		return
	}
	a.SetHoldCycle(next)
}

// Ring starts or stops the find ring on one earbud and updates both sides
// from the confirmed find state.
func (a *App) Ring(side earbuds.Side, ring bool) {
	if !side.Valid() {
		a.validationBanner(fmt.Errorf("invalid earbud side %d", uint8(side)), ToneWarning)
		return
	}
	cur := a.UI.State.Peek().Find
	if (side == earbuds.SideLeft && cur.Left == ring) || (side == earbuds.SideRight && cur.Right == ring) {
		return
	}
	a.startAction(RingPendingKey(side), func(ctx context.Context, cl *client.Client) (func(*earbuds.State), string, error) {
		got, err := cl.Ring(ctx, side, ring)
		if err != nil {
			return nil, "", err
		}
		return func(s *earbuds.State) { s.Find = got }, content.RingToast(side, ring), nil
	})
}

// SetDual turns two-device connection on or off.
func (a *App) SetDual(on bool) {
	if a.UI.State.Peek().Dual == on {
		return
	}
	a.startAction(KeyDual, func(ctx context.Context, cl *client.Client) (func(*earbuds.State), string, error) {
		got, err := cl.SetDual(ctx, on)
		if err != nil {
			return nil, "", err
		}
		return func(s *earbuds.State) { s.Dual = got }, content.DualToast(got), nil
	})
}
