/*
 * The MIT License (MIT)
 *
 * Copyright (c) 2017 Stany MARCEL <stanypub@gmail.com>
 *
 * Permission is hereby granted, free of charge, to any person obtaining a copy
 * of this software and associated documentation files (the "Software"), to deal
 * in the Software without restriction, including without limitation the rights
 * to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
 * copies of the Software, and to permit persons to whom the Software is
 * furnished to do so, subject to the following conditions:
 *
 * The above copyright notice and this permission notice shall be included in
 * all copies or substantial portions of the Software.
 *
 * THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
 * IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
 * FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
 * AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
 * LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
 * OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
 * THE SOFTWARE.
 */

package uinput

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"sync"
	"syscall"
	"unsafe"
)

// sizeofInt is sizeof(int) on every Linux architecture.
const sizeofInt = 4

const (
	// UI_SET_EVBIT ioctl code from uintput.h _IOW(UINPUT_IOCTL_BASE, 100, int).
	UI_SET_EVBIT = (((_IOC_WRITE) << _IOC_DIRSHIFT) |
		((UINPUT_IOCTL_BASE) << _IOC_TYPESHIFT) |
		((100) << _IOC_NRSHIFT) |
		((sizeofInt) << _IOC_SIZESHIFT))

	// UI_SET_KEYBIT ioctl code from uintput.h _IOW(UINPUT_IOCTL_BASE, 101, int).
	UI_SET_KEYBIT = (((_IOC_WRITE) << _IOC_DIRSHIFT) |
		((UINPUT_IOCTL_BASE) << _IOC_TYPESHIFT) |
		((101) << _IOC_NRSHIFT) |
		((sizeofInt) << _IOC_SIZESHIFT))

	// UI_SET_RELBIT ioctl code from uintput.h _IOW(UINPUT_IOCTL_BASE, 102, int).
	UI_SET_RELBIT = (((_IOC_WRITE) << _IOC_DIRSHIFT) |
		((UINPUT_IOCTL_BASE) << _IOC_TYPESHIFT) |
		((102) << _IOC_NRSHIFT) |
		((sizeofInt) << _IOC_SIZESHIFT))

	// UI_SET_ABSBIT ioctl code from uintput.h _IOW(UINPUT_IOCTL_BASE, 103, int).
	UI_SET_ABSBIT = (((_IOC_WRITE) << _IOC_DIRSHIFT) |
		((UINPUT_IOCTL_BASE) << _IOC_TYPESHIFT) |
		((103) << _IOC_NRSHIFT) |
		((sizeofInt) << _IOC_SIZESHIFT))

	// UI_SET_MSCBIT ioctl code from uintput.h _IOW(UINPUT_IOCTL_BASE, 104, int).
	UI_SET_MSCBIT = (((_IOC_WRITE) << _IOC_DIRSHIFT) |
		((UINPUT_IOCTL_BASE) << _IOC_TYPESHIFT) |
		((104) << _IOC_NRSHIFT) |
		((sizeofInt) << _IOC_SIZESHIFT))
)

// uiGetSysname returns the UI_GET_SYSNAME(len) ioctl code from uinput.h
// _IOC(_IOC_READ, UINPUT_IOCTL_BASE, 44, len).
func uiGetSysname(length int) uintptr {
	return uintptr(_IOC_READ)<<_IOC_DIRSHIFT |
		uintptr(UINPUT_IOCTL_BASE)<<_IOC_TYPESHIFT |
		uintptr(44)<<_IOC_NRSHIFT |
		uintptr(length)<<_IOC_SIZESHIFT
}

// DefaultPath is the default uinput device node.
const DefaultPath = "/dev/uinput"

// ErrNotOpen is returned when using a WriteDevice that has not been opened.
var ErrNotOpen = errors.New("uinput: device not open")

// WriteDeviceInterface define the minimal function to be implemented by a output device.
type WriteDeviceInterface interface {
	Open() error
	Close()
	Write([]byte) (int, error)
	IOCtl(uintptr, any) error
}

// WriteDevice is the actual WriteDeviceInterface.
type WriteDevice struct {
	// Path is the uinput device node, DefaultPath when empty.
	Path string
	fd   *os.File
}

// UInput struct used to store the device interface and
// a map used as a set of pressed keys.
// Its methods are safe for concurrent use.
type UInput struct {
	mu            sync.Mutex
	wd            WriteDeviceInterface
	keyPressedMap map[EventCode]bool
}

// EventCode is used for all UInput Events.
type EventCode uint16

// EventValue is used for all UInput Events Value.
type EventValue int32

// AxisSetup is the struct that must be used to initialize an ABS Event.
type AxisSetup struct {
	Code                 EventCode
	Min, Max, Fuzz, Flat EventValue
}

// Open implements WriteDeviceInterface Open for WriteDevice
// It opens the uinput device for writing.
func (wd *WriteDevice) Open() error {
	if wd.fd != nil {
		return nil
	}
	path := wd.Path
	if path == "" {
		path = DefaultPath
	}
	fd, err := os.OpenFile(path, os.O_WRONLY|syscall.O_CLOEXEC, 0) //nolint:gosec // path is chosen by the caller on purpose
	if err != nil {
		return fmt.Errorf("uinput: open: %w", err)
	}
	wd.fd = fd
	return nil
}

// Close implements WriteDeviceInterface Close for WriteDevice
// It Closes the device if opened and sends an UI_DEV_DESTROY ioctl.
func (wd *WriteDevice) Close() {
	_ = wd.Destroy()
}

// Destroy sends an UI_DEV_DESTROY ioctl and closes the device if opened,
// reporting errors. It is a no-op on a device that is not open.
func (wd *WriteDevice) Destroy() error {
	if wd.fd == nil {
		return nil
	}
	errDestroy := wd.IOCtl(UI_DEV_DESTROY, 0)
	errClose := wd.fd.Close()
	wd.fd = nil
	return errors.Join(errDestroy, errClose)
}

// Write implements WriteDeviceInterface Write for WriteDevice
// It writes len(b) bytes to the Device.
// It returns the number of bytes written and an error, if any.
// Write returns a non-nil error when n != len(b).
func (wd *WriteDevice) Write(b []byte) (int, error) {
	if wd.fd == nil {
		return 0, ErrNotOpen
	}
	n, err := wd.fd.Write(b)
	if err != nil {
		return n, fmt.Errorf("uinput: %w", err)
	}
	return n, nil
}

// IOCtl implements WriteDeviceInterface IOCtl for WriteDevice.
func (wd *WriteDevice) IOCtl(request uintptr, data any) error {
	if wd.fd == nil {
		return ErrNotOpen
	}
	var arg uintptr

	switch dt := data.(type) {
	case uintptr:
		arg = dt
	case EventCode:
		arg = uintptr(dt)
	case int:
		arg = uintptr(dt)
	case []byte:
		if len(dt) == 0 {
			return errors.New("ioctl: empty buffer")
		}
		arg = uintptr(unsafe.Pointer(unsafe.SliceData(dt))) //nolint:gosec // buffer kept alive until the syscall returns
	default:
		return fmt.Errorf("ioctl: Unable to convert: %T", data)
	}

	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, wd.fd.Fd(), request, arg)
	runtime.KeepAlive(data)
	if errno != 0 {
		return fmt.Errorf("ioctl: %w", errno)
	}

	return nil
}

// Init initializes the uinput device.
// It opens it if not already opened
// Init returns a non-nil error if not correctly initialized.
func (ui *UInput) Init(
	wd WriteDeviceInterface,
	name string,
	vendor, product, version uint16,
	keys, rels []EventCode,
	axes []AxisSetup,
	keyboard bool) error {
	return ui.init(wd, name, InputId{
		Bustype: BUS_USB,
		Vendor:  vendor,
		Product: product,
		Version: version,
	}, keys, rels, axes, keyboard)
}

// KeyEvent generates a code key event with value
// KEyEvent returns a non-nil error if not correctly generated.
func (ui *UInput) KeyEvent(code EventCode, value EventValue) error {
	ui.mu.Lock()
	defer ui.mu.Unlock()
	return ui.genEvent(EV_KEY, code, value)
}

// AbsEvent generates a code axis event with value
// AbsEvent returns a non-nil error if not correctly generated.
func (ui *UInput) AbsEvent(code EventCode, value EventValue) error {
	ui.mu.Lock()
	defer ui.mu.Unlock()
	return ui.genEvent(EV_ABS, code, value)
}

// RelEvent generates a code rel event with value
// RelEvent returns a non-nil error if not correctly generated.
func (ui *UInput) RelEvent(code EventCode, value EventValue) error {
	ui.mu.Lock()
	defer ui.mu.Unlock()
	return ui.genEvent(EV_REL, code, value)
}

// ScanEvent generates a MSC_SCAN EV_MSC event with value
// ScanEvent returns a non-nil error if not correctly generated.
func (ui *UInput) ScanEvent(value EventValue) error {
	ui.mu.Lock()
	defer ui.mu.Unlock()
	return ui.genEvent(EV_MSC, MSC_SCAN, value)
}

// SynEvent generates a SYN_REPORT EV_SYN event with value
// SynEvent returns a non-nil error if not correctly generated.
func (ui *UInput) SynEvent() error {
	ui.mu.Lock()
	defer ui.mu.Unlock()
	return ui.genEvent(EV_SYN, SYN_REPORT, 0)
}

// SetDelayPeriod sets the EV_REP REP_DELAY and REP_PERIODS
// SetDelayPeriod returns a non-nil error if not correctly set.
func (ui *UInput) SetDelayPeriod(delay, period EventValue) error {
	ui.mu.Lock()
	defer ui.mu.Unlock()
	if err := ui.genEvent(EV_REP, REP_DELAY, delay); err != nil {
		return err
	}
	if err := ui.genEvent(EV_REP, REP_PERIOD, period); err != nil {
		return err
	}
	return nil
}

// scans map keys EventCodes to ScanCodes as recorded from a logitech keyboard.
var scans = map[EventCode]EventValue{
	KEY_ESC:          0x70029,
	KEY_F1:           0x7003a,
	KEY_F2:           0x7003b,
	KEY_F3:           0x7003c,
	KEY_F4:           0x7003d,
	KEY_F5:           0x7003e,
	KEY_F6:           0x7003f,
	KEY_F7:           0x70040,
	KEY_F8:           0x70041,
	KEY_F9:           0x70042,
	KEY_F10:          0x70043,
	KEY_F11:          0x70044,
	KEY_F12:          0x70045,
	KEY_SYSRQ:        0x70046,
	KEY_SCROLLLOCK:   0x70047,
	KEY_PAUSE:        0x70048,
	KEY_GRAVE:        0x70035,
	KEY_1:            0x7001e,
	KEY_2:            0x7001f,
	KEY_3:            0x70020,
	KEY_4:            0x70021,
	KEY_5:            0x70022,
	KEY_6:            0x70023,
	KEY_7:            0x70024,
	KEY_8:            0x70025,
	KEY_9:            0x70026,
	KEY_0:            0x70027,
	KEY_MINUS:        0x7002d,
	KEY_EQUAL:        0x7002e,
	KEY_BACKSPACE:    0x7002a,
	KEY_TAB:          0x7002b,
	KEY_Q:            0x70014,
	KEY_W:            0x7001a,
	KEY_E:            0x70008,
	KEY_R:            0x70015,
	KEY_T:            0x70017,
	KEY_Y:            0x7001c,
	KEY_U:            0x70018,
	KEY_I:            0x7000c,
	KEY_O:            0x70012,
	KEY_P:            0x70013,
	KEY_LEFTBRACE:    0x7002f,
	KEY_RIGHTBRACE:   0x70030,
	KEY_ENTER:        0x70028,
	KEY_CAPSLOCK:     0x70039,
	KEY_A:            0x70004,
	KEY_S:            0x70016,
	KEY_D:            0x70007,
	KEY_F:            0x70009,
	KEY_G:            0x7000a,
	KEY_H:            0x7000b,
	KEY_J:            0x7000d,
	KEY_K:            0x7000e,
	KEY_L:            0x7000f,
	KEY_SEMICOLON:    0x70033,
	KEY_APOSTROPHE:   0x70034,
	KEY_BACKSLASH:    0x70032,
	KEY_LEFTSHIFT:    0x700e1,
	KEY_102ND:        0x70064,
	KEY_Z:            0x7001d,
	KEY_X:            0x7001b,
	KEY_C:            0x70006,
	KEY_V:            0x70019,
	KEY_B:            0x70005,
	KEY_N:            0x70011,
	KEY_M:            0x70010,
	KEY_COMMA:        0x70036,
	KEY_DOT:          0x70037,
	KEY_SLASH:        0x70038,
	KEY_RIGHTSHIFT:   0x700e5,
	KEY_LEFTCTRL:     0x700e0,
	KEY_LEFTMETA:     0x700e3,
	KEY_LEFTALT:      0x700e2,
	KEY_SPACE:        0x7002c,
	KEY_RIGHTALT:     0x700e6,
	KEY_RIGHTMETA:    0x700e7,
	KEY_COMPOSE:      0x70065,
	KEY_RIGHTCTRL:    0x700e4,
	KEY_INSERT:       0x70049,
	KEY_HOME:         0x7004a,
	KEY_PAGEUP:       0x7004b,
	KEY_DELETE:       0x7004c,
	KEY_END:          0x7004d,
	KEY_PAGEDOWN:     0x7004e,
	KEY_UP:           0x70052,
	KEY_LEFT:         0x70050,
	KEY_DOWN:         0x70051,
	KEY_RIGHT:        0x7004f,
	KEY_NUMLOCK:      0x70053,
	KEY_KPSLASH:      0x70054,
	KEY_KPASTERISK:   0x70055,
	KEY_KPMINUS:      0x70056,
	KEY_KP7:          0x7005f,
	KEY_KP8:          0x70060,
	KEY_KP9:          0x70061,
	KEY_KPPLUS:       0x70057,
	KEY_KP4:          0x7005c,
	KEY_KP5:          0x7005d,
	KEY_KP6:          0x7005e,
	KEY_KP1:          0x70059,
	KEY_KP2:          0x7005a,
	KEY_KP3:          0x7005b,
	KEY_KPENTER:      0x70058,
	KEY_KP0:          0x70062,
	KEY_KPDOT:        0x70063,
	KEY_CONFIG:       0xc0183,
	KEY_PLAYPAUSE:    0xc00cd,
	KEY_MUTE:         0xc00e2,
	KEY_VOLUMEDOWN:   0xc00ea,
	KEY_VOLUMEUP:     0xc00e9,
	KEY_HOMEPAGE:     0xc0223,
	KEY_PREVIOUSSONG: 0xc00f0,
	KEY_NEXTSONG:     0xc00f1,
	KEY_BACK:         0xc00f2,
	KEY_FORWARD:      0xc00f3,
}

// KeyPressed generates a KeyEvent and a ScanEvent for all new pressed code keys.
// It also generates a SynEvent if at least one new key is pressed.
// KeyPressed returns a non-nil error if events not correctly generated.
func (ui *UInput) KeyPressed(codes []EventCode) error {
	ui.mu.Lock()
	defer ui.mu.Unlock()
	if ui.keyPressedMap == nil {
		ui.keyPressedMap = make(map[EventCode]bool)
	}
	gensyn := false
	for _, k := range codes {
		if _, isin := ui.keyPressedMap[k]; !isin {
			gensyn = true
			ui.keyPressedMap[k] = true
			if err := ui.scanEvent(k); err != nil {
				return err
			}
			if err := ui.genEvent(EV_KEY, k, 1); err != nil {
				return err
			}
		}
	}
	if gensyn {
		return ui.genEvent(EV_SYN, SYN_REPORT, 0)
	}
	return nil
}

// KeyReleased generates a KeyEvent and a ScanEvent for all new released code keys.
// It releases all pressed keys if no codes are provided.
// It also generates a SynEvent if at least one new key is released.
// KeyReleased returns a non-nil error if events not correctly generated.
func (ui *UInput) KeyReleased(codes []EventCode) error {
	ui.mu.Lock()
	defer ui.mu.Unlock()
	gensyn := false

	// with no argument release all pressed keys
	if len(codes) == 0 {
		for k := range ui.keyPressedMap {
			gensyn = true
			delete(ui.keyPressedMap, k)
			if err := ui.scanEvent(k); err != nil {
				return err
			}
			if err := ui.genEvent(EV_KEY, k, 0); err != nil {
				return err
			}
		}
	}

	for _, k := range codes {
		if _, isin := ui.keyPressedMap[k]; isin {
			gensyn = true
			delete(ui.keyPressedMap, k)
			if err := ui.scanEvent(k); err != nil {
				return err
			}
			if err := ui.genEvent(EV_KEY, k, 0); err != nil {
				return err
			}
		}
	}
	if gensyn {
		return ui.genEvent(EV_SYN, SYN_REPORT, 0)
	}
	return nil
}

func (ui *UInput) init(
	wd WriteDeviceInterface,
	name string,
	id InputId,
	keys, rels []EventCode,
	axes []AxisSetup,
	keyboard bool) error {
	ui.mu.Lock()
	defer ui.mu.Unlock()

	ui.wd = wd
	ui.keyPressedMap = make(map[EventCode]bool)

	var uidev UInputUserDev

	// copy Name, keeping a trailing NUL
	copy(uidev.Name[:len(uidev.Name)-1], name)

	uidev.Id = id

	if err := ui.setupKeys(keys); err != nil {
		return err
	}
	if err := ui.setupAxes(axes, &uidev); err != nil {
		return err
	}
	if err := ui.setupRels(rels); err != nil {
		return err
	}
	if keyboard {
		if err := ui.setupKeyboard(); err != nil {
			return err
		}
	}
	b, err := uidev.MarshalBinary()
	if err != nil {
		return err
	}
	if err := ui.write(b); err != nil {
		return err
	}

	if err := ui.ioctl(UI_DEV_CREATE, 0); err != nil {
		return err
	}
	return nil
}

func (ui *UInput) setupKeys(keys []EventCode) error {
	if len(keys) > 0 {
		if err := ui.ioctl(UI_SET_EVBIT, EV_KEY); err != nil {
			return err
		}
	}
	for _, key := range keys {
		if err := ui.ioctl(UI_SET_KEYBIT, key); err != nil {
			return err
		}
	}
	return nil
}

func (ui *UInput) setupRels(rels []EventCode) error {
	if len(rels) > 0 {
		if err := ui.ioctl(UI_SET_EVBIT, EV_REL); err != nil {
			return err
		}
	}
	for _, rel := range rels {
		if err := ui.ioctl(UI_SET_RELBIT, rel); err != nil {
			return err
		}
	}
	return nil
}

func (ui *UInput) setupAxes(axes []AxisSetup, uidev *UInputUserDev) error {
	if len(axes) > 0 {
		if err := ui.ioctl(UI_SET_EVBIT, EV_ABS); err != nil {
			return err
		}
	}
	for _, axis := range axes {
		if int(axis.Code) >= len(uidev.Absmin) {
			return fmt.Errorf("uinput: invalid axis code %d", axis.Code)
		}
		if err := ui.ioctl(UI_SET_ABSBIT, axis.Code); err != nil {
			return err
		}
		uidev.Absmin[axis.Code] = int32(axis.Min)
		uidev.Absmax[axis.Code] = int32(axis.Max)
		uidev.Absfuzz[axis.Code] = int32(axis.Fuzz)
		uidev.Absflat[axis.Code] = int32(axis.Flat)
	}
	return nil
}

func (ui *UInput) setupKeyboard() error {
	if err := ui.ioctl(UI_SET_EVBIT, EV_MSC); err != nil {
		return err
	}
	if err := ui.ioctl(UI_SET_MSCBIT, MSC_SCAN); err != nil {
		return err
	}
	if err := ui.ioctl(UI_SET_EVBIT, EV_REP); err != nil {
		return err
	}
	return nil
}

func (ui *UInput) genEvent(eventType uint16, code EventCode, value EventValue) error {
	ev := InputEvent{
		Type:  eventType,
		Code:  uint16(code),
		Value: int32(value),
	}

	b, err := ev.MarshalBinary()
	if err != nil {
		return err
	}
	return ui.write(b)
}

// write sends b to the device and reports short writes as errors.
func (ui *UInput) write(b []byte) error {
	if ui.wd == nil {
		return ErrNotOpen
	}
	n, err := ui.wd.Write(b)
	if err != nil {
		return fmt.Errorf("uinput: write: %w", err)
	}
	if n != len(b) {
		return fmt.Errorf("uinput: short write (%d/%d bytes)", n, len(b))
	}
	return nil
}

// ioctl sends an ioctl to the device, wrapping errors with the request code.
func (ui *UInput) ioctl(request uintptr, data any) error {
	if err := ui.wd.IOCtl(request, data); err != nil {
		return fmt.Errorf("uinput: ioctl %#x: %w", request, err)
	}
	return nil
}

// scanEvent sends the scan code of k when it is known.
func (ui *UInput) scanEvent(k EventCode) error {
	scan, ok := scans[k]
	if !ok {
		return nil
	}
	return ui.genEvent(EV_MSC, MSC_SCAN, scan)
}
