// Package transport defines the Bluetooth link the app talks over, plus the
// device listing shared by the real WinRT transport and the demo simulator.
package transport

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
)

var (
	// ErrTimeout means a read finished its wait window with no reply. Links
	// return it per read so callers can keep waiting until their own deadline.
	ErrTimeout = errors.New("transport: bluetooth read timed out")
	// ErrUnsupported means this platform has no SPP transport (use the demo).
	ErrUnsupported = errors.New("transport: Bluetooth Classic SPP is only available on Windows")
)

// MaxExchangeBytes bounds a single request frame passed to a transport.
const MaxExchangeBytes = 4096

// Device is a paired Bluetooth device offered on the connect screen.
type Device struct {
	ID          string
	Name        string
	Address     string
	Paired      bool
	Connected   bool
	Recommended bool
	Demo        bool
}

// Label is the name shown to the user, falling back to the address.
func (d Device) Label() string {
	if strings.TrimSpace(d.Name) != "" {
		return d.Name
	}
	return d.Address
}

// Link is one open SPP channel. Earbuds close the channel after a reply, so a
// link normally serves one request; Read returns (0, io.EOF) once closed and
// (0, ErrTimeout) when its per-read window elapses.
type Link interface {
	Read(p []byte) (int, error)
	Write(p []byte) error
	Close() error
}

// Transport opens links to devices.
type Transport interface {
	Dial(ctx context.Context, dev Device) (Link, error)
}

// Runtime bundles device discovery with the transports that dial them.
type Runtime struct {
	// Discover lists paired devices. Nil returns none.
	Discover func(ctx context.Context) ([]Device, error)
	// Transport opens live SPP links. Required for real devices.
	Transport Transport
	// Demo is the built-in simulator transport. Nil hides the demo option.
	Demo Transport
	// DemoDevice describes the simulator entry on the connect screen.
	DemoDevice Device
}

// NormalizeAddress accepts "AA:BB:CC:DD:EE:FF", "aa-bb-..." or compact hex and
// returns lowercase colon-separated form. It rejects anything else.
func NormalizeAddress(s string) (string, error) {
	cleaned := strings.ToLower(strings.TrimSpace(s))
	cleaned = strings.NewReplacer(":", "", "-", "", " ", "").Replace(cleaned)
	if len(cleaned) != 12 {
		return "", fmt.Errorf("bluetooth address %q must have 12 hex digits", s)
	}
	for _, r := range cleaned {
		if (r < '0' || r > '9') && (r < 'a' || r > 'f') {
			return "", fmt.Errorf("bluetooth address %q contains a non-hex character", s)
		}
	}
	var b strings.Builder
	for i := 0; i < 12; i += 2 {
		if i > 0 {
			b.WriteByte(':')
		}
		b.WriteString(cleaned[i : i+2])
	}
	return b.String(), nil
}

// FormatAddress formats a 48-bit Bluetooth address as upper-case colon hex.
func FormatAddress(addr uint64) string {
	return fmt.Sprintf("%02X:%02X:%02X:%02X:%02X:%02X",
		byte(addr>>40), byte(addr>>32), byte(addr>>24), byte(addr>>16), byte(addr>>8), byte(addr))
}

// SortDevices orders devices for the connect screen: recommended first, then
// connected, then by name. The input slice is sorted in place.
func SortDevices(devs []Device) {
	sort.SliceStable(devs, func(i, j int) bool {
		a, b := devs[i], devs[j]
		if a.Recommended != b.Recommended {
			return a.Recommended
		}
		if a.Connected != b.Connected {
			return a.Connected
		}
		return strings.ToLower(a.Label()) < strings.ToLower(b.Label())
	})
}
