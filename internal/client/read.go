package client

import (
	"context"
	"fmt"

	"budsdeck/internal/earbuds"
	"budsdeck/internal/profile"
	"budsdeck/internal/protocol"
)

// ReadBattery reads left, right and case percentages.
func (c *Client) ReadBattery(ctx context.Context) (earbuds.Battery, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.readBattery(ctx)
}

func (c *Client) readBattery(ctx context.Context) (earbuds.Battery, error) {
	reply, err := c.roundTrip(ctx, protocol.BuildBatteryQuery())
	if err != nil {
		return earbuds.Battery{}, err
	}
	r, err := protocol.ParseBattery(reply)
	if err != nil {
		return earbuds.Battery{}, &ProtocolError{Op: reply.Op(), Err: err}
	}
	return earbuds.Battery{Left: r.Left, Right: r.Right, Case: r.Case}, nil
}

// ReadNoise reads the noise control mode and ANC level.
func (c *Client) ReadNoise(ctx context.Context) (profile.NoiseState, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.readNoise(ctx)
}

func (c *Client) readNoise(ctx context.Context) (profile.NoiseState, error) {
	reply, err := c.roundTrip(ctx, protocol.BuildNoiseQuery())
	if err != nil {
		return profile.NoiseState{}, err
	}
	r, err := protocol.ParseNoise(reply)
	if err != nil {
		return profile.NoiseState{}, &ProtocolError{Op: reply.Op(), Err: err}
	}
	return profile.NoiseState{Mode: profile.NoiseMode(r.Mode), Level: profile.ANCLevel(r.Level)}, nil
}

// ReadSwitches reads all four boolean switches in one property batch.
func (c *Client) ReadSwitches(ctx context.Context) (profile.SwitchStates, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.readSwitches(ctx)
}

func (c *Client) readSwitches(ctx context.Context) (profile.SwitchStates, error) {
	req, err := protocol.BuildPropertyRead(profile.SwitchReadBatch)
	if err != nil {
		return profile.SwitchStates{}, &ValidationError{Reason: err.Error()}
	}
	reply, err := c.roundTrip(ctx, req)
	if err != nil {
		return profile.SwitchStates{}, err
	}
	values, err := protocol.ParsePropertyRead(reply)
	if err != nil {
		return profile.SwitchStates{}, &ProtocolError{Op: reply.Op(), Err: err}
	}
	byID := make(map[protocol.PropertyID]uint32, len(values))
	for _, v := range values {
		byID[v.ID] = v.Value
	}
	var out profile.SwitchStates
	for _, id := range profile.AllSwitches {
		raw, ok := byID[id.Property()]
		if !ok {
			return profile.SwitchStates{}, &ProtocolError{Op: reply.Op(), Err: fmt.Errorf("switch %s (%s) missing from reply", id.Name(), id.Property())}
		}
		on, perr := profile.ParseSwitchValue(raw)
		if perr != nil {
			return profile.SwitchStates{}, &ProtocolError{Op: reply.Op(), Err: perr}
		}
		out = out.With(id, on)
	}
	return out, nil
}

// ReadGestures reads all five configurable shortcuts in one property batch.
func (c *Client) ReadGestures(ctx context.Context) (profile.GestureStates, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.readGestures(ctx)
}

func (c *Client) readGestures(ctx context.Context) (profile.GestureStates, error) {
	req, err := protocol.BuildPropertyRead(profile.GestureReadBatch)
	if err != nil {
		return profile.GestureStates{}, &ValidationError{Reason: err.Error()}
	}
	reply, err := c.roundTrip(ctx, req)
	if err != nil {
		return profile.GestureStates{}, err
	}
	values, err := protocol.ParsePropertyRead(reply)
	if err != nil {
		return profile.GestureStates{}, &ProtocolError{Op: reply.Op(), Err: err}
	}
	byID := make(map[protocol.PropertyID]uint32, len(values))
	for _, v := range values {
		byID[v.ID] = v.Value
	}
	var out profile.GestureStates
	for _, g := range profile.AllGestures {
		raw, ok := byID[g.Property()]
		if !ok {
			return profile.GestureStates{}, &ProtocolError{Op: reply.Op(), Err: fmt.Errorf("shortcut %s (%s) missing from reply", g.Name(), g.Property())}
		}
		if err := profile.ValidateGesture(g, raw); err != nil {
			return profile.GestureStates{}, &ProtocolError{Op: reply.Op(), Err: err}
		}
		out = out.With(g, raw)
	}
	return out, nil
}

// ReadHoldCycle reads the modes included in the press-and-hold cycle.
func (c *Client) ReadHoldCycle(ctx context.Context) (profile.HoldModes, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.readHoldCycle(ctx)
}

func (c *Client) readHoldCycle(ctx context.Context) (profile.HoldModes, error) {
	reply, err := c.roundTrip(ctx, protocol.BuildHoldCycleQuery())
	if err != nil {
		return 0, err
	}
	v, err := protocol.ParseHoldCycle(reply)
	if err != nil {
		return 0, &ProtocolError{Op: reply.Op(), Err: err}
	}
	bits, ok := profile.HoldModesFromValue(uint8(v))
	if !ok {
		return 0, &ProtocolError{Op: reply.Op(), Err: fmt.Errorf("hold cycle %d has no mode mapping", v)}
	}
	return bits, nil
}

// ReadFind reads which earbuds are ringing.
func (c *Client) ReadFind(ctx context.Context) (earbuds.Find, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.readFind(ctx)
}

func (c *Client) readFind(ctx context.Context) (earbuds.Find, error) {
	reply, err := c.roundTrip(ctx, protocol.BuildFindStateQuery())
	if err != nil {
		return earbuds.Find{}, err
	}
	r, err := protocol.ParseFindState(reply)
	if err != nil {
		return earbuds.Find{}, &ProtocolError{Op: reply.Op(), Err: err}
	}
	return earbuds.Find{Left: r.Left, Right: r.Right}, nil
}

// ReadDual reads the two-device (dual connection) setting.
func (c *Client) ReadDual(ctx context.Context) (bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.readDual(ctx)
}

func (c *Client) readDual(ctx context.Context) (bool, error) {
	reply, err := c.roundTrip(ctx, protocol.BuildDualQuery())
	if err != nil {
		return false, err
	}
	on, err := protocol.ParseDual(reply)
	if err != nil {
		return false, &ProtocolError{Op: reply.Op(), Err: err}
	}
	return on, nil
}

// ReadAll reads every supported value and returns a validated snapshot. It is
// used when connecting and when reconnecting after a dropped link.
func (c *Client) ReadAll(ctx context.Context) (earbuds.State, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	var s earbuds.State
	var err error
	if s.Battery, err = c.readBattery(ctx); err != nil {
		return earbuds.State{}, fmt.Errorf("battery: %w", err)
	}
	if s.Noise, err = c.readNoise(ctx); err != nil {
		return earbuds.State{}, fmt.Errorf("noise control: %w", err)
	}
	if s.Switches, err = c.readSwitches(ctx); err != nil {
		return earbuds.State{}, fmt.Errorf("sound settings: %w", err)
	}
	if s.Dual, err = c.readDual(ctx); err != nil {
		return earbuds.State{}, fmt.Errorf("dual connection: %w", err)
	}
	if s.Gestures, err = c.readGestures(ctx); err != nil {
		return earbuds.State{}, fmt.Errorf("shortcuts: %w", err)
	}
	if s.Hold, err = c.readHoldCycle(ctx); err != nil {
		return earbuds.State{}, fmt.Errorf("press-and-hold cycle: %w", err)
	}
	if s.Find, err = c.readFind(ctx); err != nil {
		return earbuds.State{}, fmt.Errorf("find state: %w", err)
	}
	if err := s.Valid(); err != nil {
		return earbuds.State{}, &ProtocolError{Op: 0, Err: err}
	}
	return s, nil
}
