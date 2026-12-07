// MIT License (MIT)

package uinput

import (
	"sync"
	"testing"
)

func countIOCtl(wd *fakeWriteDevice, req uintptr) int {
	n := 0
	for _, r := range wd.iOCtlRequestList {
		if r == req {
			n++
		}
	}
	return n
}

func TestCreateRequiresCapabilities(t *testing.T) {
	if _, err := Create("empty", WithWriteDevice(&fakeWriteDevice{})); err == nil {
		t.Error("expected error for device without capabilities")
	}
}

func TestCreateClosesOnError(t *testing.T) {
	wd := &fakeWriteDevice{iOCtlErrors: true}
	if _, err := Create("x", WithWriteDevice(wd), WithKeys(KEY_A)); err == nil {
		t.Fatal("expected error")
	}
	if !wd.closed {
		t.Error("write device not closed after failed Create")
	}
}

func TestCreateID(t *testing.T) {
	wd := &fakeWriteDevice{}
	d, err := Create("x", WithWriteDevice(wd), WithKeys(KEY_A), WithID(BUS_BLUETOOTH, 1, 2, 3))
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	dev := wd.writeBList[0]
	// struct input_id follows the 80 bytes name
	if dev[80] != BUS_BLUETOOTH || dev[82] != 1 || dev[84] != 2 || dev[86] != 3 {
		t.Errorf("unexpected input_id bytes % x", dev[80:88])
	}
}

func TestPresets(t *testing.T) {
	tests := []struct {
		name             string
		create           func(string, ...Option) (*Device, error)
		keys, rels, axes int
		keyboard         bool
	}{
		{"keyboard", NewKeyboard, KEY_MICMUTE - KEY_ESC + 1, 0, 0, true},
		{"mouse", NewMouse, 5, 4, 0, false},
		{"gamepad", NewGamepad, len(GamepadButtons), 0, len(GamepadAxes), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wd := &fakeWriteDevice{}
			d, err := tt.create(tt.name, WithWriteDevice(wd))
			if err != nil {
				t.Fatal(err)
			}
			if got := countIOCtl(wd, UI_SET_KEYBIT); got != tt.keys {
				t.Errorf("keys = %d, want %d", got, tt.keys)
			}
			if got := countIOCtl(wd, UI_SET_RELBIT); got != tt.rels {
				t.Errorf("rels = %d, want %d", got, tt.rels)
			}
			if got := countIOCtl(wd, UI_SET_ABSBIT); got != tt.axes {
				t.Errorf("axes = %d, want %d", got, tt.axes)
			}
			if got := countIOCtl(wd, UI_SET_MSCBIT) == 1; got != tt.keyboard {
				t.Errorf("keyboard = %v, want %v", got, tt.keyboard)
			}
			if countIOCtl(wd, UI_DEV_CREATE) != 1 {
				t.Error("UI_DEV_CREATE not sent")
			}
			if err := d.Close(); err != nil {
				t.Fatal(err)
			}
			if !wd.closed {
				t.Error("write device not closed")
			}
		})
	}
}

func TestMoveWheelClick(t *testing.T) {
	wd := &fakeWriteDevice{}
	d, err := NewMouse("m", WithWriteDevice(wd))
	if err != nil {
		t.Fatal(err)
	}
	wd.writeBList = nil

	if err := d.Move(3, 0); err != nil { // REL_X + SYN, zero REL_Y skipped
		t.Fatal(err)
	}
	if err := d.Wheel(-1, 2); err != nil { // REL_WHEEL + REL_HWHEEL + SYN
		t.Fatal(err)
	}
	if err := d.Click(BTN_LEFT); err != nil { // KEY + SYN, KEY + SYN
		t.Fatal(err)
	}
	want := []rawInputEvent{
		{Type: EV_REL, Code: REL_X, Value: 3},
		{Type: EV_SYN, Code: SYN_REPORT},
		{Type: EV_REL, Code: REL_WHEEL, Value: -1},
		{Type: EV_REL, Code: REL_HWHEEL, Value: 2},
		{Type: EV_SYN, Code: SYN_REPORT},
		{Type: EV_KEY, Code: BTN_LEFT, Value: 1},
		{Type: EV_SYN, Code: SYN_REPORT},
		{Type: EV_KEY, Code: BTN_LEFT, Value: 0},
		{Type: EV_SYN, Code: SYN_REPORT},
	}
	if len(wd.writeBList) != len(want) {
		t.Fatalf("got %d events, want %d", len(wd.writeBList), len(want))
	}
	for i, w := range want {
		if got := decodeEvent(t, wd.writeBList[i]); got != w {
			t.Errorf("event %d = %+v, want %+v", i, got, w)
		}
	}
}

func TestSysName(t *testing.T) {
	wd := &fakeWriteDevice{sysname: "input42"}
	d, err := NewMouse("m", WithWriteDevice(wd))
	if err != nil {
		t.Fatal(err)
	}
	got, err := d.SysName()
	if err != nil {
		t.Fatal(err)
	}
	if got != "input42" {
		t.Errorf("SysName = %q, want input42", got)
	}
	if r := wd.iOCtlRequestList[len(wd.iOCtlRequestList)-1]; r != 0x8040552c {
		t.Errorf("UI_GET_SYSNAME(64) = %#x, want 0x8040552c", r)
	}
}

func TestConcurrentEvents(t *testing.T) {
	wd := &fakeWriteDevice{}
	d, err := NewKeyboard("k", WithWriteDevice(wd))
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Go(func() { _ = d.KeyTap(EventCode(KEY_A + i)) })
	}
	wg.Wait()
}
