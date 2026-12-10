//go:build windows

package windows

import (
	"unsafe"
)

var (
	procSendInput = modUser32.NewProc("SendInput")
	procSetCursor = modUser32.NewProc("SetCursorPos")
)

const (
	inputMouse    = 0
	inputKeyboard = 1

	mouseLeftDown = 0x0002
	mouseLeftUp   = 0x0004

	keyEventKeyUp   = 0x0002
	keyEventUnicode = 0x0004
)

type mouseInput struct {
	dx        int32
	dy        int32
	mouseData uint32
	flags     uint32
	time      uint32
	extra     uintptr
}

type keyInput struct {
	vk    uint16
	scan  uint16
	flags uint32
	time  uint32
	extra uintptr
}

type inputRecord struct {
	kind uint32
	_    uint32
	data [4]uintptr
}

func sendInput(records ...inputRecord) error {
	if len(records) == 0 {
		return nil
	}
	sent, _, err := procSendInput.Call(uintptr(len(records)), uintptr(unsafe.Pointer(&records[0])), unsafe.Sizeof(records[0]))
	if int(sent) != len(records) {
		return err
	}
	return nil
}

func mouseRecord(flags uint32) inputRecord {
	rec := inputRecord{kind: inputMouse}
	mouse := (*mouseInput)(unsafe.Pointer(&rec.data[0]))
	mouse.flags = flags
	return rec
}

func clickAt(x, y int32) error {
	if r, _, err := procSetCursor.Call(uintptr(int(x)), uintptr(int(y))); r == 0 {
		return err
	}
	return sendInput(mouseRecord(mouseLeftDown), mouseRecord(mouseLeftUp))
}

func typeUnicode(text string) error {
	records := make([]inputRecord, 0, len(text)*2)
	for _, r := range text {
		if r > 0xFFFF {
			records = append(records, keyRecord(r, keyEventUnicode)...)
			continue
		}
		records = append(records, keyRecord(r, keyEventUnicode)...)
	}
	return sendInput(records...)
}

func keyRecord(r rune, flags uint32) []inputRecord {
	down := inputRecord{kind: inputKeyboard}
	key := (*keyInput)(unsafe.Pointer(&down.data[0]))
	key.scan = uint16(r)
	key.flags = flags

	up := inputRecord{kind: inputKeyboard}
	keyUp := (*keyInput)(unsafe.Pointer(&up.data[0]))
	keyUp.scan = uint16(r)
	keyUp.flags = flags | keyEventKeyUp
	return []inputRecord{down, up}
}
