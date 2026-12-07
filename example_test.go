// MIT License (MIT)

package uinput_test

import (
	"log"

	"github.com/ynsta/uinput"
)

func ExampleNewKeyboard() {
	kbd, err := uinput.NewKeyboard("my keyboard")
	if err != nil {
		log.Fatal(err)
	}
	defer kbd.Close()

	// Shift+A
	if err := kbd.KeyTap(uinput.KEY_LEFTSHIFT, uinput.KEY_A); err != nil {
		log.Fatal(err)
	}
}

func ExampleNewMouse() {
	mouse, err := uinput.NewMouse("my mouse")
	if err != nil {
		log.Fatal(err)
	}
	defer mouse.Close()

	_ = mouse.Move(10, -5)
	_ = mouse.Wheel(-1, 0)
	_ = mouse.Click(uinput.BTN_LEFT)
}

func ExampleCreate() {
	dev, err := uinput.Create("my device",
		uinput.WithID(uinput.BUS_USB, 0x1234, 0x5678, 1),
		uinput.WithKeys(uinput.BTN_A, uinput.BTN_B),
		uinput.WithAbsAxes(uinput.AxisSetup{Code: uinput.ABS_X, Min: -512, Max: 512, Flat: 8}),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer dev.Close()

	_ = dev.AbsEvent(uinput.ABS_X, 100)
	_ = dev.SynEvent()
}
