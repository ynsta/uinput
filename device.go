// MIT License (MIT)

package uinput

import (
	"bytes"
	"errors"
	"fmt"
	"path/filepath"
)

// Device is a virtual input device created with Create, NewKeyboard,
// NewMouse or NewGamepad. All UInput event methods are available on it.
// Its methods are safe for concurrent use.
type Device struct {
	UInput

	wd WriteDeviceInterface
}

type config struct {
	path     string
	wd       WriteDeviceInterface
	id       InputId
	keys     []EventCode
	rels     []EventCode
	axes     []AxisSetup
	keyboard bool
}

// Option configures a Device created with Create.
type Option func(*config)

// WithPath sets the uinput device node (DefaultPath by default).
func WithPath(path string) Option {
	return func(c *config) { c.path = path }
}

// WithWriteDevice uses wd instead of opening the uinput device node.
// It is mostly useful for testing.
func WithWriteDevice(wd WriteDeviceInterface) Option {
	return func(c *config) { c.wd = wd }
}

// WithID sets the device bus type, vendor, product and version
// (BUS_USB and zero identifiers by default).
func WithID(bustype, vendor, product, version uint16) Option {
	return func(c *config) {
		c.id = InputId{Bustype: bustype, Vendor: vendor, Product: product, Version: version}
	}
}

// WithKeys enables the given EV_KEY codes (keys and buttons).
func WithKeys(codes ...EventCode) Option {
	return func(c *config) { c.keys = append(c.keys, codes...) }
}

// WithRelAxes enables the given EV_REL codes.
func WithRelAxes(codes ...EventCode) Option {
	return func(c *config) { c.rels = append(c.rels, codes...) }
}

// WithAbsAxes enables the given EV_ABS axes with their ranges.
func WithAbsAxes(axes ...AxisSetup) Option {
	return func(c *config) { c.axes = append(c.axes, axes...) }
}

// WithKeyboard enables MSC_SCAN scan codes and key auto repeat (EV_REP).
func WithKeyboard() Option {
	return func(c *config) { c.keyboard = true }
}

// Create opens the uinput device node and creates a virtual device named
// name with the given options. The returned Device must be closed.
func Create(name string, opts ...Option) (*Device, error) {
	c := config{id: InputId{Bustype: BUS_USB}}
	for _, opt := range opts {
		opt(&c)
	}
	if len(c.keys) == 0 && len(c.rels) == 0 && len(c.axes) == 0 {
		return nil, errors.New("uinput: device has no keys, relative or absolute axes")
	}

	wd := c.wd
	if wd == nil {
		wd = &WriteDevice{Path: c.path}
	}
	if err := wd.Open(); err != nil {
		return nil, fmt.Errorf("uinput: create %q: %w", name, err)
	}

	d := &Device{wd: wd}
	if err := d.init(wd, name, c.id, c.keys, c.rels, c.axes, c.keyboard); err != nil {
		wd.Close()
		return nil, err
	}
	return d, nil
}

// Close destroys the virtual device and closes the uinput device node.
func (d *Device) Close() error {
	// best effort: do not leave keys pressed, but always destroy
	_ = d.KeyReleased(nil)
	d.mu.Lock()
	defer d.mu.Unlock()
	if wd, ok := d.wd.(interface{ Destroy() error }); ok {
		if err := wd.Destroy(); err != nil {
			return fmt.Errorf("uinput: close: %w", err)
		}
		return nil
	}
	d.wd.Close()
	return nil
}

// SysName returns the kernel name of the device, such as "input42"
// (UI_GET_SYSNAME, Linux >= 3.15).
func (d *Device) SysName() (string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	buf := make([]byte, 64)
	if err := d.wd.IOCtl(uiGetSysname(len(buf)), buf); err != nil {
		return "", fmt.Errorf("uinput: get sysname: %w", err)
	}
	name, _, _ := bytes.Cut(buf, []byte{0})
	return string(name), nil
}

// EventPath returns the evdev node of the device, such as
// "/dev/input/event7". udev may need a short time after creation before
// the node exists.
func (d *Device) EventPath() (string, error) {
	sys, err := d.SysName()
	if err != nil {
		return "", err
	}
	matches, err := filepath.Glob(filepath.Join("/sys/devices/virtual/input", sys, "event*"))
	if err != nil {
		return "", fmt.Errorf("uinput: %w", err)
	}
	if len(matches) == 0 {
		return "", fmt.Errorf("uinput: no event node found for %s", sys)
	}
	return filepath.Join("/dev/input", filepath.Base(matches[0])), nil
}

// KeyTap presses then releases the given keys, with a SynEvent after each step.
func (ui *UInput) KeyTap(codes ...EventCode) error {
	if err := ui.KeyPressed(codes); err != nil {
		return err
	}
	return ui.KeyReleased(codes)
}

// Click presses then releases a button (for example BTN_LEFT).
func (ui *UInput) Click(button EventCode) error {
	return ui.KeyTap(button)
}

// Move moves the pointer by dx, dy (REL_X, REL_Y) and sends a SynEvent.
func (ui *UInput) Move(dx, dy EventValue) error {
	return ui.relEvents([2]EventCode{REL_X, REL_Y}, dx, dy)
}

// Wheel scrolls by vertical and horizontal notches (REL_WHEEL, REL_HWHEEL)
// and sends a SynEvent.
func (ui *UInput) Wheel(vertical, horizontal EventValue) error {
	return ui.relEvents([2]EventCode{REL_WHEEL, REL_HWHEEL}, vertical, horizontal)
}

func (ui *UInput) relEvents(codes [2]EventCode, a, b EventValue) error {
	ui.mu.Lock()
	defer ui.mu.Unlock()
	for i, v := range [2]EventValue{a, b} {
		if v == 0 {
			continue
		}
		if err := ui.genEvent(EV_REL, codes[i], v); err != nil {
			return err
		}
	}
	return ui.genEvent(EV_SYN, SYN_REPORT, 0)
}
