package client

import (
	"context"
	"errors"
	"fmt"
	"io"
	"sync"
	"time"

	"budsdeck/internal/protocol"
	"budsdeck/internal/transport"
)

// Options tune timeouts and read-back confirmation. Zero fields take the
// defaults below.
type Options struct {
	// ReadWait is how long a read waits for its matching reply.
	ReadWait time.Duration
	// WriteWait is how long a write waits for an optional acknowledgement.
	// When it elapses the write proceeds to read-back confirmation anyway.
	WriteWait time.Duration
	// ConfirmAttempts is how many read-backs are tried after a write.
	ConfirmAttempts int
	// ConfirmDelay is a pause between read-back attempts. A negative value
	// disables the pause; zero takes DefaultConfirmDelay.
	ConfirmDelay time.Duration
}

// Defaults for the earbuds, which close the SPP channel after each exchange
// and apply property writes about half a second to a second after acking.
const (
	DefaultReadWait        = 2500 * time.Millisecond
	DefaultWriteWait       = 1500 * time.Millisecond
	DefaultConfirmAttempts = 7
	DefaultConfirmDelay    = 120 * time.Millisecond
)

func (o Options) withDefaults() Options {
	if o.ReadWait <= 0 {
		o.ReadWait = DefaultReadWait
	}
	if o.WriteWait <= 0 {
		o.WriteWait = DefaultWriteWait
	}
	if o.ConfirmAttempts <= 0 {
		o.ConfirmAttempts = DefaultConfirmAttempts
	}
	if o.ConfirmDelay < 0 {
		o.ConfirmDelay = 0
	} else if o.ConfirmDelay == 0 {
		o.ConfirmDelay = DefaultConfirmDelay
	}
	return o
}

// Client talks to one device over a transport. Every public method is
// serialised, because the earbuds accept one SPP conversation at a time.
type Client struct {
	tr   transport.Transport
	dev  transport.Device
	opts Options
	mu   sync.Mutex
}

// New returns a client with default timeouts.
func New(tr transport.Transport, dev transport.Device) *Client {
	return NewWithOptions(tr, dev, Options{})
}

// NewWithOptions returns a client with custom timeouts.
func NewWithOptions(tr transport.Transport, dev transport.Device, opts Options) *Client {
	return &Client{tr: tr, dev: dev, opts: opts.withDefaults()}
}

// Device returns the device this client is bound to.
func (c *Client) Device() transport.Device { return c.dev }

// exchange dials, sends req and reads frames until a reply with req's op
// arrives, the read window elapses, or the channel closes.
func (c *Client) exchange(ctx context.Context, req protocol.Frame, wait time.Duration) ([]protocol.Frame, error) {
	if err := protocol.CheckOutgoing(req); err != nil {
		return nil, err
	}
	raw, err := protocol.Encode(req)
	if err != nil {
		return nil, &ValidationError{Reason: err.Error()}
	}
	if err := ctx.Err(); err != nil {
		return nil, &LinkError{Op: req.Op(), Stage: "connect", Err: err}
	}
	link, err := c.tr.Dial(ctx, c.dev)
	if err != nil {
		return nil, &LinkError{Op: req.Op(), Stage: "connect", Err: err}
	}
	defer link.Close()
	if err := link.Write(raw); err != nil {
		return nil, &LinkError{Op: req.Op(), Stage: "send", Err: err}
	}

	deadline := time.Now().Add(wait)
	var (
		frames []protocol.Frame
		acc    []byte
		tmp    = make([]byte, 512)
	)
	for time.Now().Before(deadline) {
		n, rerr := link.Read(tmp)
		if n > 0 {
			acc = append(acc, tmp[:n]...)
			got, rest, derr := protocol.DecodeSome(acc)
			if derr != nil {
				return frames, &ProtocolError{Op: req.Op(), Err: derr}
			}
			acc = rest
			frames = append(frames, got...)
			if _, ok := replyFor(frames, req.Op()); ok {
				return frames, nil
			}
		}
		if rerr != nil {
			switch {
			case errors.Is(rerr, transport.ErrTimeout):
				continue
			case errors.Is(rerr, io.EOF):
				if err := ctx.Err(); err != nil {
					return frames, &LinkError{Op: req.Op(), Stage: "receive", Err: err}
				}
				return frames, fmt.Errorf("%w: %s", ErrNoResponse, protocol.OpString(req.Op()))
			default:
				return frames, &LinkError{Op: req.Op(), Stage: "receive", Err: rerr}
			}
		}
	}
	if err := ctx.Err(); err != nil {
		return frames, &LinkError{Op: req.Op(), Stage: "receive", Err: err}
	}
	return frames, fmt.Errorf("%w: %s", ErrNoResponse, protocol.OpString(req.Op()))
}

func replyFor(frames []protocol.Frame, op protocol.Op) (protocol.Frame, bool) {
	for _, f := range frames {
		if f.Op() == op {
			return f, true
		}
	}
	return protocol.Frame{}, false
}

// roundTrip sends a read request and returns its first matching reply, turning
// an explicit error TLV into *protocol.Rejection.
func (c *Client) roundTrip(ctx context.Context, req protocol.Frame) (protocol.Frame, error) {
	frames, err := c.exchange(ctx, req, c.opts.ReadWait)
	if err != nil {
		return protocol.Frame{}, err
	}
	reply, ok := replyFor(frames, req.Op())
	if !ok {
		return protocol.Frame{}, fmt.Errorf("%w: %s", ErrNoResponse, protocol.OpString(req.Op()))
	}
	rej, isRej, rerr := protocol.IsRejection(reply)
	if rerr != nil {
		return protocol.Frame{}, &ProtocolError{Op: req.Op(), Err: rerr}
	}
	if isRej {
		return protocol.Frame{}, rej
	}
	return reply, nil
}

// sendWrite sends a write and interprets an optional acknowledgement. A
// missing acknowledgement is fine: read-back is the authority. An explicit
// non-OK result TLV is returned as *protocol.Rejection.
func (c *Client) sendWrite(ctx context.Context, req protocol.Frame) error {
	frames, err := c.exchange(ctx, req, c.opts.WriteWait)
	if err != nil {
		if errors.Is(err, ErrNoResponse) {
			return nil
		}
		return err
	}
	if reply, ok := replyFor(frames, req.Op()); ok {
		rej, isRej, rerr := protocol.IsRejection(reply)
		if rerr != nil {
			return &ProtocolError{Op: req.Op(), Err: rerr}
		}
		if isRej {
			return rej
		}
	}
	return nil
}

// confirm polls check until it reports confirmed, the attempts run out, or a
// link error interrupts the polling.
func (c *Client) confirm(ctx context.Context, setting string, check func() (bool, error)) error {
	for attempt := 0; attempt < c.opts.ConfirmAttempts; attempt++ {
		if attempt > 0 && c.opts.ConfirmDelay > 0 {
			timer := time.NewTimer(c.opts.ConfirmDelay)
			select {
			case <-ctx.Done():
				timer.Stop()
				return &LinkError{Op: 0, Stage: "confirm", Err: ctx.Err()}
			case <-timer.C:
			}
		}
		ok, err := check()
		if err != nil {
			return err
		}
		if ok {
			return nil
		}
	}
	return &NotConfirmedError{Setting: setting}
}
