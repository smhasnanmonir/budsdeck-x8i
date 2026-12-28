//go:build !windows

// Package winrt provides the Windows Bluetooth Classic SPP transport. On
// other systems the demo earbuds are available, but live RFCOMM is not.
package winrt

import (
	"context"

	"budsdeck/internal/transport"
)

// Transport is a stub on non-Windows systems.
type Transport struct{}

// New returns the unsupported-platform transport.
func New() *Transport { return &Transport{} }

// Dial always returns transport.ErrUnsupported.
func (t *Transport) Dial(context.Context, transport.Device) (transport.Link, error) {
	return nil, transport.ErrUnsupported
}

// Discover returns no devices on non-Windows systems.
func Discover(context.Context) ([]transport.Device, error) { return nil, nil }
