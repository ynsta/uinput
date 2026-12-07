// MIT License (MIT)

// Package uinput creates virtual input devices (keyboards, mice, gamepads
// or any custom combination of keys and axes) through the Linux uinput
// kernel module.
//
// The package is pure Go (no cgo) and only works on Linux. The user needs
// write access to /dev/uinput.
//
// Quick start:
//
//	kbd, err := uinput.NewKeyboard("my keyboard")
//	if err != nil {
//		log.Fatal(err)
//	}
//	defer kbd.Close()
//	err = kbd.KeyTap(uinput.KEY_LEFTSHIFT, uinput.KEY_A)
//
// Custom devices are built with Create and options:
//
//	dev, err := uinput.Create("my device",
//		uinput.WithID(uinput.BUS_USB, 0x1234, 0x5678, 1),
//		uinput.WithKeys(uinput.BTN_A, uinput.BTN_B),
//		uinput.WithAbsAxes(uinput.AxisSetup{Code: uinput.ABS_X, Min: -512, Max: 512}),
//	)
//
// The lower level UInput type with Init is kept for compatibility.
package uinput
