//go:build windows

package winrt

import (
	"errors"
	"runtime"
	"sync"

	"github.com/go-ole/go-ole"
)

var (
	loopOnce sync.Once
	loopCh   chan func()
	loopErr  error
)

// callWinRT runs fn on one dedicated, OS-locked MTA thread. WinRT objects are
// created, used and released on that thread only, which avoids apartment and
// thread-affinity problems when Go moves goroutines between OS threads.
func callWinRT(fn func()) {
	loopOnce.Do(func() {
		loopCh = make(chan func())
		started := make(chan error, 1)
		go func() {
			runtime.LockOSThread()
			defer runtime.UnlockOSThread()
			started <- ole.RoInitialize(1) // RO_INIT_MULTITHREADED
			for f := range loopCh {
				f()
			}
		}()
		loopErr = <-started
	})
	done := make(chan struct{})
	loopCh <- func() {
		defer close(done)
		fn()
	}
	<-done
}

// initError reports whether the WinRT apartment failed to start.
func initError() error {
	callWinRT(func() {})
	return loopErr
}

var errWinRTInit = errors.New("winrt: runtime initialization failed")
