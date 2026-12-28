package protocol

import "fmt"

// Op identifies a service/command pair: (service << 8) | command.
type Op uint16

// Operations used by the X8i feature set. Anything not in this list is
// rejected by CheckOutgoing, so an unsafe command can never be sent by
// accident.
const (
	OpBattery       Op = 0x0108
	OpPropertyRead  Op = 0x013A
	OpPropertyWrite Op = 0x0139

	OpNoiseRead  Op = 0x2B2A
	OpNoiseWrite Op = 0x2B04

	OpFindState Op = 0x2B76
	OpFindWrite Op = 0x2B73

	OpHoldCycleRead  Op = 0x2B19
	OpHoldCycleWrite Op = 0x2B18

	OpDualRead  Op = 0x2B2E
	OpDualWrite Op = 0x2B2F
)

// ServiceOf returns the service byte of an op.
func ServiceOf(op Op) byte { return byte(op >> 8) }

// CommandOf returns the command byte of an op.
func CommandOf(op Op) byte { return byte(op) }

// OpOf builds an op from a frame's service and command bytes.
func OpOf(service, command byte) Op { return Op(uint16(service)<<8 | uint16(command)) }

// OpString formats an op as "SS CC".
func OpString(op Op) string { return fmt.Sprintf("%02X %02X", byte(op>>8), byte(op)) }
