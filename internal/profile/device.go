// Package profile holds the facts of the HONOR CHOICE Earbuds X8i (AXRM):
// addresses, allowed values and the rules that govern them. It has no I/O
// and no UI copy, so every rule can be tested on its own.
package profile

import (
	"errors"
	"fmt"
	"strings"
)

// Device identity. These are protocol facts, not branding assets.
const (
	DeviceName = "HONOR CHOICE Earbuds X8i"
	Model      = "VLN-ME00"
	ProductID  = "AXRM"
	SPPShortID = 0x1101
	SPPUUID    = "00001101-0000-1000-8000-00805f9b34fb"
	FormFactor = "earbuds"
)

// LooksLikeX8i reports whether a Bluetooth device name appears to be an X8i.
// Only names containing the model family or model number match, so other
// HONOR CHOICE earbuds are not presented as supported by mistake.
func LooksLikeX8i(name string) bool {
	n := strings.ToLower(strings.TrimSpace(name))
	if n == "" {
		return false
	}
	for _, needle := range []string{"x8i", "vln-me00", "vln me00", "vlnme00"} {
		if strings.Contains(n, needle) {
			return true
		}
	}
	return false
}

// AddressLabel masks the middle octets of a Bluetooth address for display.
func AddressLabel(address string) string {
	parts := strings.Split(strings.ToUpper(strings.TrimSpace(address)), ":")
	if len(parts) != 6 {
		if len(address) == 12 {
			parts = []string{address[0:2], address[2:4], address[4:6], address[6:8], address[8:10], address[10:12]}
		} else {
			return address
		}
	}
	return fmt.Sprintf("%s:%s:••:••:%s:%s", parts[0], parts[1], parts[4], parts[5])
}

// ConflictError says a switch cannot be turned on while other switches are on.
type ConflictError struct {
	ID       SwitchID
	Blockers []SwitchID
}

func (e *ConflictError) Error() string {
	names := make([]string, len(e.Blockers))
	for i, b := range e.Blockers {
		names[i] = b.Name()
	}
	return fmt.Sprintf("%s cannot be turned on while %s is on", e.ID.Name(), strings.Join(names, ", "))
}

// ErrMinHoldModes is returned when removing a mode would leave fewer than two
// modes in the press-and-hold cycle. The X8i protocol only defines pairs and
// the full three-mode cycle.
var ErrMinHoldModes = errors.New("profile: a press-and-hold cycle needs at least two modes")
