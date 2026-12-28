package client

import (
	"context"
	"fmt"

	"budsdeck/internal/earbuds"
	"budsdeck/internal/profile"
	"budsdeck/internal/protocol"
)

// SetNoise changes noise control and confirms the change by reading 2B 2A
// back until it reports the requested mode and level.
func (c *Client) SetNoise(ctx context.Context, mode profile.NoiseMode, level profile.ANCLevel) (profile.NoiseState, error) {
	if err := profile.ValidateNoise(mode, level); err != nil {
		return profile.NoiseState{}, &ValidationError{Reason: err.Error()}
	}
	c.mu.Lock()
	defer c.mu.Unlock()

	req, err := protocol.BuildNoiseWrite(uint8(mode), uint8(level))
	if err != nil {
		return profile.NoiseState{}, &ValidationError{Reason: err.Error()}
	}
	if err := c.sendWrite(ctx, req); err != nil {
		return profile.NoiseState{}, err
	}
	want := profile.NoiseState{Mode: mode, Level: level}
	var got profile.NoiseState
	err = c.confirm(ctx, "noise control", func() (bool, error) {
		var rerr error
		got, rerr = c.readNoise(ctx)
		if rerr != nil {
			return false, rerr
		}
		return got == want, nil
	})
	return got, err
}

// SetSwitch toggles one sound setting (4.0-4.3) and confirms it by reading the
// switch batch back. Mutex rules are enforced here as a second line of
// defence: SetSwitch reads the current switches before sending anything.
func (c *Client) SetSwitch(ctx context.Context, id profile.SwitchID, on bool) (profile.SwitchStates, error) {
	if !id.Valid() {
		return profile.SwitchStates{}, &ValidationError{Reason: fmt.Sprintf("unknown switch %d", uint8(id))}
	}
	c.mu.Lock()
	defer c.mu.Unlock()

	current, err := c.readSwitches(ctx)
	if err != nil {
		return profile.SwitchStates{}, err
	}
	if err := profile.ValidateSwitchChange(current, id, on); err != nil {
		return current, &ValidationError{Reason: err.Error()}
	}
	if current.On(id) == on {
		return current, nil
	}
	if err := c.sendWrite(ctx, protocol.BuildPropertyWrite(id.Property(), profile.SwitchValue(on))); err != nil {
		return current, err
	}
	var got profile.SwitchStates
	err = c.confirm(ctx, id.Name(), func() (bool, error) {
		var rerr error
		got, rerr = c.readSwitches(ctx)
		if rerr != nil {
			return false, rerr
		}
		return got.On(id) == on, nil
	})
	return got, err
}

// SetGesture changes one shortcut property and confirms it by reading the
// shortcut batch back.
func (c *Client) SetGesture(ctx context.Context, g profile.GestureSetting, value uint32) (profile.GestureStates, error) {
	if err := profile.ValidateGesture(g, value); err != nil {
		return profile.GestureStates{}, &ValidationError{Reason: err.Error()}
	}
	c.mu.Lock()
	defer c.mu.Unlock()

	if err := c.sendWrite(ctx, protocol.BuildPropertyWrite(g.Property(), value)); err != nil {
		return profile.GestureStates{}, err
	}
	var got profile.GestureStates
	err := c.confirm(ctx, g.Name(), func() (bool, error) {
		var rerr error
		got, rerr = c.readGestures(ctx)
		if rerr != nil {
			return false, rerr
		}
		return got.Value(g) == value, nil
	})
	return got, err
}

// SetHoldCycle changes which modes are in the press-and-hold cycle and
// confirms the cycle by reading 2B 19 back.
func (c *Client) SetHoldCycle(ctx context.Context, bits profile.HoldModes) (profile.HoldModes, error) {
	value, ok := profile.HoldCycleValue(bits)
	if !ok {
		return 0, &ValidationError{Reason: "a press-and-hold cycle needs at least two modes"}
	}
	c.mu.Lock()
	defer c.mu.Unlock()

	req, err := protocol.BuildHoldCycleWrite(protocol.HoldCycleValue(value))
	if err != nil {
		return 0, &ValidationError{Reason: err.Error()}
	}
	if err := c.sendWrite(ctx, req); err != nil {
		return 0, err
	}
	var got profile.HoldModes
	err = c.confirm(ctx, "press-and-hold cycle", func() (bool, error) {
		var rerr error
		got, rerr = c.readHoldCycle(ctx)
		if rerr != nil {
			return false, rerr
		}
		return got == bits, nil
	})
	return got, err
}

// Ring starts or stops the find ring on one earbud and confirms the state by
// reading 2B 76 back.
func (c *Client) Ring(ctx context.Context, side earbuds.Side, ring bool) (earbuds.Find, error) {
	wire, ok := side.Wire()
	if !ok {
		return earbuds.Find{}, &ValidationError{Reason: fmt.Sprintf("invalid earbud side %d", uint8(side))}
	}
	c.mu.Lock()
	defer c.mu.Unlock()

	req, err := protocol.BuildFindWrite(wire, ring)
	if err != nil {
		return earbuds.Find{}, &ValidationError{Reason: err.Error()}
	}
	if err := c.sendWrite(ctx, req); err != nil {
		return earbuds.Find{}, err
	}
	var got earbuds.Find
	err = c.confirm(ctx, "find earbuds", func() (bool, error) {
		var rerr error
		got, rerr = c.readFind(ctx)
		if rerr != nil {
			return false, rerr
		}
		if side == earbuds.SideLeft {
			return got.Left == ring, nil
		}
		return got.Right == ring, nil
	})
	return got, err
}

// SetDual turns dual connection on or off and confirms it by reading 2B 2E.
func (c *Client) SetDual(ctx context.Context, on bool) (bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if err := c.sendWrite(ctx, protocol.BuildDualWrite(on)); err != nil {
		return false, err
	}
	var got bool
	err := c.confirm(ctx, "dual connection", func() (bool, error) {
		var rerr error
		got, rerr = c.readDual(ctx)
		if rerr != nil {
			return false, rerr
		}
		return got == on, nil
	})
	return got, err
}
