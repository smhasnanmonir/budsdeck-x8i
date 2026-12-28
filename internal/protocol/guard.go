package protocol

import "fmt"

// ForbiddenError is returned when code tries to send a command outside the
// app's reviewed feature set, including all destructive device operations.
type ForbiddenError struct {
	Op     Op
	Reason string
}

func (e *ForbiddenError) Error() string {
	return fmt.Sprintf("protocol: refusing to send %s (%s)", OpString(e.Op), e.Reason)
}

// allowedOps is the closed list of operations this app can send. Everything
// else is refused, including factory reset (01 0D), connection legality
// (01 13), unpair actions (2B 34), and the firmware/log/temperature services.
var allowedOps = map[Op]bool{
	OpBattery:        true,
	OpPropertyRead:   true,
	OpPropertyWrite:  true,
	OpNoiseRead:      true,
	OpNoiseWrite:     true,
	OpFindState:      true,
	OpFindWrite:      true,
	OpHoldCycleRead:  true,
	OpHoldCycleWrite: true,
	OpDualRead:       true,
	OpDualWrite:      true,
}

// forbiddenServices maps whole services that must never be addressed.
var forbiddenServices = map[byte]string{
	0x09: "firmware update service",
	0x0A: "device log service",
	0xC0: "account-bound temperature service",
}

// forbiddenOps names destructive operations even though they are already
// outside allowedOps, so error messages explain why.
var forbiddenOps = map[Op]string{
	0x010D: "factory reset",
	0x0113: "connection legality",
	0x2B34: "paired-device action (unpair)",
	0x2B36: "automatic connection of paired devices",
}

// CheckOutgoing validates that f is a safe, supported command before it is
// encoded and written to the transport.
func CheckOutgoing(f Frame) error {
	op := f.Op()
	if reason, ok := forbiddenOps[op]; ok {
		return &ForbiddenError{Op: op, Reason: reason}
	}
	if reason, ok := forbiddenServices[f.Service]; ok {
		return &ForbiddenError{Op: op, Reason: reason}
	}
	if !allowedOps[op] {
		return &ForbiddenError{Op: op, Reason: "command is not in the X8i allowlist"}
	}
	return nil
}
