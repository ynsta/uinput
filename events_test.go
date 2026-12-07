// MIT License (MIT)

package uinput

import (
	"encoding/binary"
	"errors"
	"testing"
	"unsafe"
)

func decodeEvent(t *testing.T, b []byte) rawInputEvent {
	t.Helper()
	if len(b) != int(unsafe.Sizeof(rawInputEvent{})) {
		t.Fatalf("event size = %d, want %d", len(b), unsafe.Sizeof(rawInputEvent{}))
	}
	off := len(b) - 8
	return rawInputEvent{
		Type:  binary.NativeEndian.Uint16(b[off:]),
		Code:  binary.NativeEndian.Uint16(b[off+2:]),
		Value: int32(binary.NativeEndian.Uint32(b[off+4:])),
	}
}

func TestGenEventEncoding(t *testing.T) {
	wd := &fakeWriteDevice{}
	ui := &UInput{wd: wd}
	if err := ui.AbsEvent(ABS_X, -42); err != nil {
		t.Fatal(err)
	}
	ev := decodeEvent(t, wd.writeBList[0])
	if ev.Type != EV_ABS || ev.Code != ABS_X || ev.Value != -42 {
		t.Errorf("got %+v", ev)
	}
}

func TestSetupKeyboardSetsMscScanBit(t *testing.T) {
	wd := &fakeWriteDevice{}
	ui := &UInput{wd: wd}
	if err := ui.setupKeyboard(); err != nil {
		t.Fatal(err)
	}
	want := []uintptr{UI_SET_EVBIT, UI_SET_MSCBIT, UI_SET_EVBIT}
	for i, r := range want {
		if wd.iOCtlRequestList[i] != r {
			t.Errorf("ioctl %d = %#x, want %#x", i, wd.iOCtlRequestList[i], r)
		}
	}
}

func TestKeyPressedReleased(t *testing.T) {
	wd := &fakeWriteDevice{}
	var ui UInput
	if err := ui.Init(wd, "kbd", 1, 2, 3, []EventCode{KEY_A}, nil, nil, true); err != nil {
		t.Fatal(err)
	}
	wd.writeBList = nil

	if err := ui.KeyPressed([]EventCode{KEY_A, BTN_A}); err != nil {
		t.Fatal(err)
	}
	// KEY_A: scan + key, BTN_A: key only (no scan code), then SYN
	if got := len(wd.writeBList); got != 4 {
		t.Fatalf("writes after press = %d, want 4", got)
	}
	// pressing again is a no-op
	if err := ui.KeyPressed([]EventCode{KEY_A}); err != nil {
		t.Fatal(err)
	}
	if got := len(wd.writeBList); got != 4 {
		t.Fatalf("writes after repeated press = %d, want 4", got)
	}
	// release all
	if err := ui.KeyReleased(nil); err != nil {
		t.Fatal(err)
	}
	if got := len(wd.writeBList); got != 8 {
		t.Fatalf("writes after release = %d, want 8", got)
	}
	last := decodeEvent(t, wd.writeBList[7])
	if last.Type != EV_SYN || last.Code != SYN_REPORT {
		t.Errorf("last event = %+v, want SYN_REPORT", last)
	}
}

func TestKeyPressedWithoutInit(t *testing.T) {
	ui := &UInput{wd: &fakeWriteDevice{}}
	if err := ui.KeyPressed([]EventCode{KEY_A}); err != nil {
		t.Fatal(err)
	}
}

func TestInitErrors(t *testing.T) {
	var ui UInput
	err := ui.Init(&fakeWriteDevice{iOCtlErrors: true}, "x", 0, 0, 0, []EventCode{KEY_A}, nil, nil, false)
	if err == nil {
		t.Error("expected ioctl error")
	}
	err = ui.Init(&fakeWriteDevice{writeErrors: true}, "x", 0, 0, 0, nil, nil, nil, false)
	if err == nil {
		t.Error("expected write error")
	}
	err = ui.Init(&fakeWriteDevice{}, "x", 0, 0, 0, nil, nil, []AxisSetup{{Code: ABS_CNT}}, false)
	if err == nil {
		t.Error("expected invalid axis error")
	}
}

func TestWriteDeviceNotOpen(t *testing.T) {
	var wd WriteDevice
	if _, err := wd.Write([]byte{0}); !errors.Is(err, ErrNotOpen) {
		t.Errorf("Write err = %v, want ErrNotOpen", err)
	}
	if err := wd.IOCtl(UI_DEV_CREATE, 0); !errors.Is(err, ErrNotOpen) {
		t.Errorf("IOCtl err = %v, want ErrNotOpen", err)
	}
	wd.Close() // must not panic
}

func TestUserDevSize(t *testing.T) {
	b, err := (&UInputUserDev{}).MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	// sizeof(struct uinput_user_dev) on Linux
	if len(b) != 1116 {
		t.Errorf("size = %d, want 1116", len(b))
	}
}
