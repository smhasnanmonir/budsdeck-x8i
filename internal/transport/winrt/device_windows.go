//go:build windows

package winrt

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"

	"budsdeck/internal/transport"
)

var (
	bth            = syscall.NewLazyDLL("bthprops.cpl")
	procFirstDev   = bth.NewProc("BluetoothFindFirstDevice")
	procNextDev    = bth.NewProc("BluetoothFindNextDevice")
	procDevClose   = bth.NewProc("BluetoothFindDeviceClose")
	procFirstRadio = bth.NewProc("BluetoothFindFirstRadio")
	procRadioClose = bth.NewProc("BluetoothFindRadioClose")
	procRadioInfo  = bth.NewProc("BluetoothGetRadioInfo")

	radioOnce sync.Once
	radioMAC  string
	radioErr  error
)

type deviceSearchParams struct {
	Size                uint32
	ReturnAuthenticated uint32
	ReturnRemembered    uint32
	ReturnUnknown       uint32
	ReturnConnected     uint32
	IssueInquiry        uint32
	TimeoutMultiplier   uint8
	_                   [7]byte
	Radio               uintptr
}

type systemTime struct {
	Year, Month, DayOfWeek, Day  uint16
	Hour, Minute, Second, Millis uint16
}

type deviceInfo struct {
	Size          uint32
	Address       uint64
	ClassOfDevice uint32
	Connected     uint32
	Remembered    uint32
	Authenticated uint32
	LastSeen      systemTime
	LastUsed      systemTime
	Name          [248]uint16
}

type radioFindParams struct{ Size uint32 }

type radioInfo struct {
	Size          uint32
	Address       uint64
	Name          [248]uint16
	ClassOfDevice uint32
	LMPSubversion uint16
	Manufacturer  uint16
}

// Discover lists paired (remembered or authenticated) Classic Bluetooth
// devices. The earbuds must be paired in Windows Settings; no inquiry runs,
// so the call is quick and does not wake nearby devices.
func Discover(ctx context.Context) ([]transport.Device, error) {
	params := deviceSearchParams{
		Size:                uint32(unsafe.Sizeof(deviceSearchParams{})),
		ReturnAuthenticated: 1,
		ReturnRemembered:    1,
		ReturnConnected:     1,
	}
	var info deviceInfo
	info.Size = uint32(unsafe.Sizeof(info))
	handle, _, callErr := procFirstDev.Call(uintptr(unsafe.Pointer(&params)), uintptr(unsafe.Pointer(&info)))
	if handle == 0 {
		// No paired devices is a normal empty result, not an error.
		_ = callErr
		return nil, nil
	}
	defer procDevClose.Call(handle)

	var out []transport.Device
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		name := windows.UTF16ToString(info.Name[:])
		if name != "" && info.Address != 0 && uint32(info.Address>>40) != 0 {
			addr := transport.FormatAddress(info.Address)
			out = append(out, transport.Device{
				ID:          addr,
				Name:        name,
				Address:     addr,
				Paired:      true,
				Connected:   info.Connected != 0,
				Recommended: isX8iName(name),
			})
		}
		info.Size = uint32(unsafe.Sizeof(info))
		r, _, _ := procNextDev.Call(handle, uintptr(unsafe.Pointer(&info)))
		if r == 0 {
			break
		}
	}
	transport.SortDevices(out)
	return out, nil
}

// localRadioMAC returns the local Bluetooth adapter address as lowercase
// xx:xx:xx:xx:xx:xx, cached for the process lifetime.
func localRadioMAC() (string, error) {
	radioOnce.Do(func() {
		params := radioFindParams{Size: uint32(unsafe.Sizeof(radioFindParams{}))}
		var radio uintptr
		h, _, _ := procFirstRadio.Call(uintptr(unsafe.Pointer(&params)), uintptr(unsafe.Pointer(&radio)))
		if h != 0 {
			procRadioClose.Call(h)
		}
		if radio == 0 {
			radioErr = errors.New("no Bluetooth radio found")
			return
		}
		defer syscall.CloseHandle(syscall.Handle(radio))
		var info radioInfo
		info.Size = uint32(unsafe.Sizeof(info))
		r, _, _ := procRadioInfo.Call(radio, uintptr(unsafe.Pointer(&info)))
		if r != 0 {
			radioErr = fmt.Errorf("BluetoothGetRadioInfo failed: %w", syscall.Errno(r))
			return
		}
		a := info.Address
		radioMAC = fmt.Sprintf("%02x:%02x:%02x:%02x:%02x:%02x",
			byte(a>>40), byte(a>>32), byte(a>>24), byte(a>>16), byte(a>>8), byte(a))
	})
	return radioMAC, radioErr
}
