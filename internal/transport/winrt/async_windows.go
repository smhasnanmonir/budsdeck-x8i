//go:build windows

package winrt

import (
	"context"
	"errors"
	"fmt"
	"time"
	"unsafe"

	"github.com/go-ole/go-ole"
	"github.com/saltosystems/winrt-go/windows/foundation"
)

var errAsyncTimeout = errors.New("winrt: async operation timed out")

const pollInterval = 12 * time.Millisecond

// waitAction waits for an IAsyncAction such as StreamSocket.ConnectAsync.
func waitAction(ctx context.Context, action *foundation.IAsyncAction, timeout time.Duration) error {
	if action == nil {
		return errors.New("winrt: nil IAsyncAction")
	}
	infoPtr := action.MustQueryInterface(ole.NewGUID(foundation.GUIDIAsyncInfo))
	if infoPtr == nil {
		return errors.New("winrt: IAsyncAction has no IAsyncInfo")
	}
	defer infoPtr.Release()
	return waitInfo(ctx, (*foundation.IAsyncInfo)(unsafe.Pointer(infoPtr)), timeout)
}

// waitOp waits for an IAsyncOperationWithProgress (ReadAsync / WriteAsync).
// On timeout the operation is cancelled and allowed to settle so the stream
// accepts another read afterwards.
func waitOp(ctx context.Context, op *foundation.IAsyncOperationWithProgress, timeout time.Duration) error {
	if op == nil {
		return errors.New("winrt: nil IAsyncOperationWithProgress")
	}
	infoPtr := op.MustQueryInterface(ole.NewGUID(foundation.GUIDIAsyncInfo))
	if infoPtr == nil {
		return errors.New("winrt: operation has no IAsyncInfo")
	}
	defer infoPtr.Release()
	return waitInfo(ctx, (*foundation.IAsyncInfo)(unsafe.Pointer(infoPtr)), timeout)
}

func waitInfo(ctx context.Context, info *foundation.IAsyncInfo, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for {
		if err := ctx.Err(); err != nil {
			_ = info.Cancel()
			settle(info)
			return err
		}
		status, err := info.GetStatus()
		if err != nil {
			return fmt.Errorf("winrt: async status: %w", err)
		}
		switch status {
		case foundation.AsyncStatusCompleted:
			return nil
		case foundation.AsyncStatusError:
			code, _ := info.GetErrorCode()
			return fmt.Errorf("winrt: async error 0x%08X", uint32(code.Value))
		case foundation.AsyncStatusCanceled:
			return errAsyncTimeout
		}
		if time.Now().After(deadline) {
			_ = info.Cancel()
			settle(info)
			return errAsyncTimeout
		}
		time.Sleep(pollInterval)
	}
}

// settle waits briefly for a cancelled operation to leave the Started state,
// because Windows rejects a new operation on the same stream while one is open.
func settle(info *foundation.IAsyncInfo) {
	until := time.Now().Add(1500 * time.Millisecond)
	for time.Now().Before(until) {
		status, err := info.GetStatus()
		if err != nil || status != foundation.AsyncStatusStarted {
			return
		}
		time.Sleep(pollInterval)
	}
}
