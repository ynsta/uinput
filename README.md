# uinput go binding

[![Go Reference](https://pkg.go.dev/badge/github.com/ynsta/uinput.svg)](https://pkg.go.dev/github.com/ynsta/uinput)

Pure [Go](https://go.dev/) package to create virtual keyboards, mice, gamepads,
or any custom combination of keys and axes under Linux, through the
[uinput](https://www.kernel.org/doc/html/latest/input/uinput.html) kernel module.

- pure Go, no cgo (`CGO_ENABLED=0` works), no dependencies, Go 1.27+
- ready-made keyboard, mouse and Xbox 360 style gamepad
- custom devices: keys/buttons, relative axes, absolute axes with min/max/fuzz/flat, scan codes and key repeat
- helpers: `KeyTap`, `KeyPressed`/`KeyReleased`, `Move`, `Wheel`, `Click`
- `EventPath()` returns the matching `/dev/input/eventN` node
- safe for concurrent use

> [!NOTE]
> **Maintenance status:** this project is maintained on a best-effort basis and is
> not actively developed. Issues and pull requests are welcome but may take time.
> See [Similar projects](#similar-projects) for alternatives.

## Install

```shell
go get github.com/ynsta/uinput
```

## Usage

Keyboard:

```go
kbd, err := uinput.NewKeyboard("my keyboard")
if err != nil {
	log.Fatal(err)
}
defer kbd.Close()

// Shift+A
if err := kbd.KeyTap(uinput.KEY_LEFTSHIFT, uinput.KEY_A); err != nil {
	log.Fatal(err)
}
```

Mouse:

```go
mouse, err := uinput.NewMouse("my mouse")
if err != nil {
	log.Fatal(err)
}
defer mouse.Close()

_ = mouse.Move(10, -5)
_ = mouse.Wheel(-1, 0)
_ = mouse.Click(uinput.BTN_LEFT)
```

Custom device:

```go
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
```

Available options: `WithPath`, `WithID`, `WithKeys`, `WithRelAxes`, `WithAbsAxes`,
`WithKeyboard` (scan codes and auto repeat) and `WithWriteDevice` (for tests).

The original low-level API (`UInput.Init` with a `WriteDevice`) is still available.

A complete gamepad example is in [`examples/gamepad`](examples/gamepad/main.go):

```shell
go run ./examples/gamepad
```

## Permissions

The user must have the permission to write to `/dev/uinput`. The configuration is distribution specific but should be similar to this:

1. Load the module if needed: `sudo modprobe uinput`
2. Add your user to the `input` group:
   ```shell
   sudo gpasswd --add $USER input
   ```
3. Create `/etc/udev/rules.d/99-uinput.rules` with:
   ```shell
   KERNEL=="uinput", MODE="0660", GROUP="input", OPTIONS+="static_node=uinput"
   ```
4. Reload udev `sudo udevadm control --reload`

## Tests

```shell
go test -race ./...
golangci-lint run ./...   # or: make
```

Tests use a fake device and do not need access to `/dev/uinput`.

## Similar projects

Several ideas of this package come from these projects:

- [jbdemonte/virtual-device](https://github.com/jbdemonte/virtual-device): builder API, many device profiles
- [holoplot/go-evdev](https://github.com/holoplot/go-evdev): evdev reading and uinput device creation/cloning
- [bendahl/uinput](https://github.com/bendahl/uinput) (archived): simple keyboard/mouse/gamepad constructors

Constants were originally extracted from the kernel headers with [c-for-go](https://github.com/xlab/c-for-go).
