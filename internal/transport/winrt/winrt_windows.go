//go:build windows

package winrt

import (
	"context"
	"errors"
	"fmt"
	"io"
	"sync"
	"sync/atomic"
	"time"

	"github.com/saltosystems/winrt-go/windows/foundation"
	"github.com/saltosystems/winrt-go/windows/networking"
	"github.com/saltosystems/winrt-go/windows/networking/sockets"
	"github.com/saltosystems/winrt-go/windows/storage/streams"

	"budsdeck/internal/profile"
	"budsdeck/internal/transport"
)

const (
	connectTimeout = 12 * time.Second
	readTimeout    = 700 * time.Millisecond
	writeTimeout   = 5 * time.Second
)

// Transport opens RFCOMM SPP links through the WinRT StreamSocket stack. It
// works on Windows 10/11 without cgo and without the legacy AF_BTH socket
// path, which rejects many earbuds with WSAEADDRNOTAVAIL.
type Transport struct{}

// New returns the Windows SPP transport.
func New() *Transport { return &Transport{} }

// Dial connects to dev's standard SPP service.
func (t *Transport) Dial(ctx context.Context, dev transport.Device) (transport.Link, error) {
	if err := initError(); err != nil {
		return nil, fmt.Errorf("winrt: %v: %w", errWinRTInit, err)
	}
	remote, err := transport.NormalizeAddress(dev.Address)
	if err != nil {
		return nil, err
	}
	local, err := localRadioMAC()
	if err != nil {
		return nil, fmt.Errorf("bluetooth radio: %w", err)
	}
	// WinRT addresses an RFCOMM endpoint by the radio pair and SPP UUID.
	service := fmt.Sprintf("Bluetooth#Bluetooth%s-%s#RFCOMM:00000000:{%s}", local, remote, profile.SPPUUID)

	var (
		ln      *link
		dialErr error
	)
	callWinRT(func() {
		host, err := networking.HostNameCreateHostName(remote)
		if err != nil {
			dialErr = fmt.Errorf("winrt: create host name: %w", err)
			return
		}
		defer host.Release()
		socket, err := sockets.NewStreamSocket()
		if err != nil {
			dialErr = fmt.Errorf("winrt: create StreamSocket: %w", err)
			return
		}
		action, err := socket.ConnectAsync(host, service)
		if err != nil {
			_ = socket.Close()
			socket.Release()
			dialErr = fmt.Errorf("winrt: connect: %w", err)
			return
		}
		err = waitAction(ctx, action, connectTimeout)
		if err == nil {
			err = action.GetResults()
		}
		action.Release()
		if err != nil {
			_ = socket.Close()
			socket.Release()
			dialErr = fmt.Errorf("winrt: connect %s: %w", remote, err)
			return
		}
		input, err := socket.GetInputStream()
		if err != nil {
			_ = socket.Close()
			socket.Release()
			dialErr = fmt.Errorf("winrt: input stream: %w", err)
			return
		}
		output, err := socket.GetOutputStream()
		if err != nil {
			input.Release()
			_ = socket.Close()
			socket.Release()
			dialErr = fmt.Errorf("winrt: output stream: %w", err)
			return
		}
		ln = &link{
			socket:   socket,
			input:    input,
			output:   output,
			ctx:      ctx,
			readBuf:  newBuffer(1024),
			writeBuf: newBuffer(transport.MaxExchangeBytes),
		}
	})
	if dialErr != nil {
		return nil, dialErr
	}
	return ln, nil
}

// link is one RFCOMM SPP channel. Read, Write and Close each call into the
// WinRT loop thread.
type link struct {
	socket *sockets.StreamSocket
	input  *streams.IInputStream
	output *streams.IOutputStream
	ctx    context.Context

	readBuf  *buffer
	writeBuf *buffer
	closed   atomic.Bool
	closeMu  sync.Mutex
}

// Write sends all of p.
func (l *link) Write(p []byte) error {
	if l.closed.Load() {
		return io.ErrClosedPipe
	}
	var werr error
	callWinRT(func() {
		if !l.writeBuf.set(p) {
			werr = fmt.Errorf("winrt: write of %d bytes exceeds buffer", len(p))
			return
		}
		op, err := l.output.WriteAsync(l.writeBuf.ibuf())
		if err != nil {
			werr = fmt.Errorf("winrt: WriteAsync: %w", err)
			return
		}
		err = waitOp(l.ctx, op, writeTimeout)
		op.Release()
		if err != nil {
			werr = fmt.Errorf("winrt: write: %w", err)
		}
	})
	return werr
}

// Read reads whatever is available within readTimeout. It returns
// transport.ErrTimeout when nothing arrived in that window and io.EOF when the
// remote side closed the SPP channel.
func (l *link) Read(p []byte) (int, error) {
	if l.closed.Load() {
		return 0, io.EOF
	}
	if len(p) == 0 {
		return 0, nil
	}
	var (
		n     int
		rerr  error
		limit = min(len(p), 1024)
	)
	callWinRT(func() {
		l.readBuf.reset()
		op, err := l.input.ReadAsync(l.readBuf.ibuf(), uint32(limit), streams.InputStreamOptionsPartial)
		if err != nil {
			rerr = fmt.Errorf("winrt: ReadAsync: %w", err)
			return
		}
		err = waitOp(l.ctx, op, readTimeout)
		op.Release()
		if err != nil {
			if errors.Is(err, errAsyncTimeout) {
				rerr = transport.ErrTimeout
			} else if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				rerr = io.EOF
			} else {
				rerr = fmt.Errorf("winrt: read: %w", err)
			}
			return
		}
		if l.readBuf.length == 0 {
			rerr = io.EOF
			return
		}
		n = copy(p[:limit], l.readBuf.data[:l.readBuf.length])
	})
	return n, rerr
}

// Close releases the WinRT objects and closes the socket.
func (l *link) Close() error {
	l.closeMu.Lock()
	defer l.closeMu.Unlock()
	if l.closed.Swap(true) {
		return nil
	}
	callWinRT(func() {
		_ = l.socket.Close()
		if l.input != nil {
			l.input.Release()
		}
		if l.output != nil {
			l.output.Release()
		}
		l.socket.Release()
	})
	return nil
}

// compile-time references keep generated packages in the import graph
// explicit for documentation readers.
var _ = foundation.AsyncStatusCompleted
