// Package client is the high-level X8i conversation layer: it encodes
// requests, validates replies, retries read-back confirmation after writes,
// and only ever returns state reported by the earbuds.
package client

import (
	"errors"
	"fmt"

	"budsdeck/internal/protocol"
)

// ErrNoResponse means the earbud channel closed or timed out before a reply
// with the requested op arrived.
var ErrNoResponse = errors.New("client: no matching reply from earbuds")

// LinkError is a transport failure: dial, send or receive did not complete.
type LinkError struct {
	Op    protocol.Op
	Stage string // "connect", "send" or "receive"
	Err   error
}

func (e *LinkError) Error() string {
	return fmt.Sprintf("client: %s %s failed: %v", e.Stage, protocol.OpString(e.Op), e.Err)
}

func (e *LinkError) Unwrap() error { return e.Err }

// ProtocolError is a reply that arrived but violated the framing or message
// format. It is treated as a link failure because the conversation can no
// longer be trusted.
type ProtocolError struct {
	Op  protocol.Op
	Err error
}

func (e *ProtocolError) Error() string {
	return fmt.Sprintf("client: invalid reply to %s: %v", protocol.OpString(e.Op), e.Err)
}

func (e *ProtocolError) Unwrap() error { return e.Err }

// ValidationError is returned before any Bluetooth traffic when a requested
// change is outside the X8i's allowed values.
type ValidationError struct {
	Reason string
}

func (e *ValidationError) Error() string { return "client: " + e.Reason }

// NotConfirmedError means the earbuds acknowledged a write but repeated
// read-backs never showed the requested value. The app keeps showing the
// confirmed old value.
type NotConfirmedError struct {
	Setting string
}

func (e *NotConfirmedError) Error() string {
	return fmt.Sprintf("earbuds did not confirm the change to %s", e.Setting)
}

// IsLinkFailure reports whether err means the Bluetooth conversation itself
// failed (as opposed to a rejected value, a mutex conflict or an unconfirmed
// write). The app starts its reconnect loop on link failures.
func IsLinkFailure(err error) bool {
	if err == nil {
		return false
	}
	var (
		linkErr *LinkError
		protoEr *ProtocolError
		validEr *ValidationError
		notConf *NotConfirmedError
		rej     *protocol.Rejection
		forbid  *protocol.ForbiddenError
	)
	switch {
	case errors.As(err, &linkErr), errors.As(err, &protoEr), errors.Is(err, ErrNoResponse):
		return true
	case errors.As(err, &validEr), errors.As(err, &notConf), errors.As(err, &rej), errors.As(err, &forbid):
		return false
	default:
		return true
	}
}
