// MIT License (MIT)

package uinput

// KeyboardKeys returns the key codes from KEY_ESC to KEY_MICMUTE.
func KeyboardKeys() []EventCode {
	keys := make([]EventCode, 0, KEY_MICMUTE-KEY_ESC+1)
	for k := EventCode(KEY_ESC); k <= KEY_MICMUTE; k++ {
		keys = append(keys, k)
	}
	return keys
}

// NewKeyboard creates a virtual keyboard with all standard keys,
// scan codes and auto repeat. Extra options are applied last.
func NewKeyboard(name string, opts ...Option) (*Device, error) {
	return Create(name, append([]Option{
		WithKeys(KeyboardKeys()...),
		WithKeyboard(),
	}, opts...)...)
}

// NewMouse creates a virtual mouse with left, right, middle, side and
// extra buttons, relative X/Y motion and vertical/horizontal wheels.
// Extra options are applied last.
func NewMouse(name string, opts ...Option) (*Device, error) {
	return Create(name, append([]Option{
		WithKeys(BTN_LEFT, BTN_RIGHT, BTN_MIDDLE, BTN_SIDE, BTN_EXTRA),
		WithRelAxes(REL_X, REL_Y, REL_WHEEL, REL_HWHEEL),
	}, opts...)...)
}

// GamepadButtons are the buttons of an Xbox 360 style gamepad.
var GamepadButtons = []EventCode{
	BTN_A, BTN_B, BTN_X, BTN_Y,
	BTN_TL, BTN_TR,
	BTN_SELECT, BTN_START, BTN_MODE,
	BTN_THUMBL, BTN_THUMBR,
}

// GamepadAxes are the axes of an Xbox 360 style gamepad.
var GamepadAxes = []AxisSetup{
	{Code: ABS_X, Min: -32768, Max: 32767, Fuzz: 16, Flat: 128},
	{Code: ABS_Y, Min: -32768, Max: 32767, Fuzz: 16, Flat: 128},
	{Code: ABS_RX, Min: -32768, Max: 32767, Fuzz: 16, Flat: 128},
	{Code: ABS_RY, Min: -32768, Max: 32767, Fuzz: 16, Flat: 128},
	{Code: ABS_Z, Min: 0, Max: 255},
	{Code: ABS_RZ, Min: 0, Max: 255},
	{Code: ABS_HAT0X, Min: -1, Max: 1},
	{Code: ABS_HAT0Y, Min: -1, Max: 1},
}

// NewGamepad creates a virtual Xbox 360 style gamepad, reporting the
// Microsoft X-Box 360 pad USB identifiers (use WithID to change them).
// Extra options are applied last.
func NewGamepad(name string, opts ...Option) (*Device, error) {
	return Create(name, append([]Option{
		WithID(BUS_USB, 0x045e, 0x028e, 0x110),
		WithKeys(GamepadButtons...),
		WithAbsAxes(GamepadAxes...),
	}, opts...)...)
}
