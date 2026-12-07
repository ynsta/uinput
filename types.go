// MIT License (MIT)

package uinput

import (
	"bytes"
	"encoding/binary"
	"syscall"
)

// InputEvent as declared in linux/input.h.
// The timestamp is left to zero: the kernel fills it in.
type InputEvent struct {
	Type  uint16
	Code  uint16
	Value int32
}

// InputId as declared in linux/input.h.
type InputId struct {
	Bustype uint16
	Vendor  uint16
	Product uint16
	Version uint16
}

// UInputAbsSetup as declared in linux/uinput.h.
type UInputAbsSetup struct {
	Code uint16
}

// UInputFfErase as declared in linux/uinput.h.
type UInputFfErase struct {
	RequestId uint32
	Retval    int32
	EffectId  uint32
}

// UInputFfUpload as declared in linux/uinput.h.
type UInputFfUpload struct {
	RequestId uint32
	Retval    int32
}

// UInputSetup as declared in linux/uinput.h.
type UInputSetup struct {
	Id           InputId
	Name         [UINPUT_MAX_NAME_SIZE]byte
	FfEffectsMax uint32
}

// UInputUserDev as declared in linux/uinput.h (struct uinput_user_dev).
type UInputUserDev struct {
	Name         [UINPUT_MAX_NAME_SIZE]byte
	Id           InputId
	FfEffectsMax uint32
	Absmax       [ABS_CNT]int32
	Absmin       [ABS_CNT]int32
	Absfuzz      [ABS_CNT]int32
	Absflat      [ABS_CNT]int32
}

// rawInputEvent mirrors the kernel struct input_event layout,
// including the struct timeval whose size depends on the architecture.
type rawInputEvent struct {
	Time  syscall.Timeval
	Type  uint16
	Code  uint16
	Value int32
}

// MarshalBinary returns the native kernel representation of the event.
func (ev InputEvent) MarshalBinary() ([]byte, error) {
	var buf bytes.Buffer
	err := binary.Write(&buf, binary.NativeEndian, rawInputEvent{
		Type:  ev.Type,
		Code:  ev.Code,
		Value: ev.Value,
	})
	return buf.Bytes(), err
}

// MarshalBinary returns the native kernel representation of the device setup.
func (dev *UInputUserDev) MarshalBinary() ([]byte, error) {
	var buf bytes.Buffer
	err := binary.Write(&buf, binary.NativeEndian, dev)
	return buf.Bytes(), err
}
