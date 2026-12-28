//go:build windows && live

package client

import (
	"context"
	"os"
	"testing"
	"time"

	"budsdeck/internal/earbuds"
	"budsdeck/internal/profile"
	"budsdeck/internal/transport"
	"budsdeck/internal/transport/winrt"
)

// TestLiveReadAndVerify runs against a real X8i. It is opt-in:
//
//	$env:BUDSDECK_LIVE_ADDR="12:34:56:78:9A:BC"
//	go test -tags "windows live" ./internal/client -run Live -v
//
// It only reads state and toggles Game mode on and back off, confirming each
// write by read-back. The earbuds must be paired and connected to Windows,
// and HONOR AI Space must not be holding the SPP channel.
func TestLiveReadAndVerify(t *testing.T) {
	addr := os.Getenv("BUDSDECK_LIVE_ADDR")
	if addr == "" {
		t.Skip("BUDSDECK_LIVE_ADDR is not set")
	}
	norm, err := transport.NormalizeAddress(addr)
	if err != nil {
		t.Fatal(err)
	}
	dev := transport.Device{ID: norm, Name: profile.DeviceName, Address: norm, Paired: true, Recommended: true}
	c := New(winrt.New(), dev)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	started := time.Now()
	state, err := c.ReadAll(ctx)
	if err != nil {
		t.Fatalf("ReadAll: %v", err)
	}
	t.Logf("ReadAll in %v: %+v", time.Since(started), state)
	if err := state.Valid(); err != nil {
		t.Fatalf("state invalid: %v", err)
	}

	// Toggle Game mode to the opposite value, confirm read-back, then restore.
	want := !state.Switches.GameMode
	sw, err := c.SetSwitch(ctx, profile.SwitchGameMode, want)
	if err != nil {
		t.Fatalf("SetSwitch(GameMode=%v): %v", want, err)
	}
	if sw.GameMode != want {
		t.Fatalf("game mode = %v, want %v", sw.GameMode, want)
	}
	restored, err := c.SetSwitch(ctx, profile.SwitchGameMode, state.Switches.GameMode)
	if err != nil {
		t.Fatalf("restore GameMode=%v: %v", state.Switches.GameMode, err)
	}
	if restored.GameMode != state.Switches.GameMode {
		t.Fatalf("game mode restore = %v, want %v", restored.GameMode, state.Switches.GameMode)
	}

	// Exercise a ring start/stop on the left bud for a very short time.
	if _, err := c.Ring(ctx, earbuds.SideLeft, true); err != nil {
		t.Logf("ring left start: %v", err)
	} else if f, err := c.Ring(ctx, earbuds.SideLeft, false); err != nil {
		t.Fatalf("ring left stop: %v", err)
	} else if f.Left {
		t.Fatal("left bud still ringing after stop")
	}
	t.Logf("live read/toggle/restore OK in %v", time.Since(started))
}
