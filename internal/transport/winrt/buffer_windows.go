//go:build windows

package winrt

import (
	"sync"
	"sync/atomic"
	"syscall"
	"unsafe"

	"github.com/go-ole/go-ole"
	"github.com/saltosystems/winrt-go/windows/storage/streams"
)

// buffer is a minimal Go implementation of WinRT's IBuffer plus the
// IBufferByteAccess tear-off that StreamSocket reads and writes use. Its
// first field is the vtable pointer, so a *buffer IS the COM interface
// pointer. All COM calls happen on the single WinRT loop thread.
//
// The callbacks below take typed pointers rather than uintptr arguments so
// COM's pointer values arrive as Go pointers and go vet stays clean.

var (
	iidIBuffer          = ole.NewGUID("{905A0FE0-BC53-11DF-8C49-001E4FC686DA}")
	iidBufferByteAccess = ole.NewGUID("{905A0FEF-BC53-11DF-8C49-001E4FC686DA}")

	bufferOnce  sync.Once
	bufferTable [9]uintptr
	accessTable [4]uintptr
)

const (
	hrOK           = uintptr(0)
	hrNoInterface  = uintptr(0x80004002)
	hrNotImpl      = uintptr(0x80004001)
	hrInvalidState = uintptr(0x8000000D)
)

type buffer struct {
	vtbl   *[9]uintptr
	access bufferByteAccess
	data   []byte
	length uint32
	refs   int32
}

type bufferByteAccess struct {
	vtbl  *[4]uintptr
	owner *buffer
}

func initBufferVtable() {
	bufferOnce.Do(func() {
		bufferTable[0] = syscall.NewCallback(bufferQueryInterface)
		bufferTable[1] = syscall.NewCallback(bufferAddRef)
		bufferTable[2] = syscall.NewCallback(bufferRelease)
		bufferTable[3] = syscall.NewCallback(func(unsafe.Pointer, *uint32, *unsafe.Pointer) uintptr { return hrNotImpl })
		bufferTable[4] = syscall.NewCallback(func(unsafe.Pointer, *unsafe.Pointer) uintptr { return hrNotImpl })
		bufferTable[5] = syscall.NewCallback(func(_ unsafe.Pointer, level *int32) uintptr {
			*level = 0 // BaseTrust
			return hrOK
		})
		bufferTable[6] = syscall.NewCallback(func(this unsafe.Pointer, out *uint32) uintptr {
			b := (*buffer)(this)
			*out = uint32(len(b.data))
			return hrOK
		})
		bufferTable[7] = syscall.NewCallback(func(this unsafe.Pointer, out *uint32) uintptr {
			b := (*buffer)(this)
			*out = b.length
			return hrOK
		})
		bufferTable[8] = syscall.NewCallback(func(this unsafe.Pointer, value uint32) uintptr {
			b := (*buffer)(this)
			if value > uint32(len(b.data)) {
				return hrInvalidState
			}
			b.length = value
			return hrOK
		})
		accessTable[0] = syscall.NewCallback(accessQueryInterface)
		accessTable[1] = syscall.NewCallback(func(this unsafe.Pointer) uintptr {
			a := (*bufferByteAccess)(this)
			return uintptr(atomic.AddInt32(&a.owner.refs, 1))
		})
		accessTable[2] = syscall.NewCallback(func(this unsafe.Pointer) uintptr {
			a := (*bufferByteAccess)(this)
			return uintptr(atomic.AddInt32(&a.owner.refs, -1))
		})
		accessTable[3] = syscall.NewCallback(func(this unsafe.Pointer, out *unsafe.Pointer) uintptr {
			a := (*bufferByteAccess)(this)
			if len(a.owner.data) == 0 {
				return hrInvalidState
			}
			*out = unsafe.Pointer(&a.owner.data[0])
			return hrOK
		})
	})
}

func newBuffer(capacity int) *buffer {
	initBufferVtable()
	b := &buffer{vtbl: &bufferTable, data: make([]byte, capacity), refs: 1}
	b.access = bufferByteAccess{vtbl: &accessTable, owner: b}
	return b
}

func (b *buffer) ibuf() *streams.IBuffer { return (*streams.IBuffer)(unsafe.Pointer(b)) }

func (b *buffer) reset() { b.length = 0 }

func (b *buffer) set(p []byte) bool {
	if len(p) > len(b.data) {
		return false
	}
	copy(b.data, p)
	b.length = uint32(len(p))
	return true
}

func bufferQueryInterface(this unsafe.Pointer, iid *ole.GUID, out *unsafe.Pointer) uintptr {
	b := (*buffer)(this)
	switch {
	case *iid == *ole.IID_IUnknown, *iid == *ole.IID_IInspectable, *iid == *iidIBuffer:
		*out = this
		atomic.AddInt32(&b.refs, 1)
		return hrOK
	case *iid == *iidBufferByteAccess:
		*out = unsafe.Pointer(&b.access)
		atomic.AddInt32(&b.refs, 1)
		return hrOK
	}
	return hrNoInterface
}

func bufferAddRef(this unsafe.Pointer) uintptr {
	b := (*buffer)(this)
	return uintptr(atomic.AddInt32(&b.refs, 1))
}

func bufferRelease(this unsafe.Pointer) uintptr {
	b := (*buffer)(this)
	return uintptr(atomic.AddInt32(&b.refs, -1))
}

func accessQueryInterface(this unsafe.Pointer, iid *ole.GUID, out *unsafe.Pointer) uintptr {
	a := (*bufferByteAccess)(this)
	b := a.owner
	switch {
	case *iid == *ole.IID_IUnknown, *iid == *ole.IID_IInspectable, *iid == *iidIBuffer:
		*out = unsafe.Pointer(b)
		atomic.AddInt32(&b.refs, 1)
		return hrOK
	case *iid == *iidBufferByteAccess:
		*out = this
		atomic.AddInt32(&b.refs, 1)
		return hrOK
	}
	return hrNoInterface
}
