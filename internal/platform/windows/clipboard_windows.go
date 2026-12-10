//go:build windows

package windows

import (
	"errors"
	"time"
	"unsafe"

	"github.com/neko233-com/acdesktop/internal/contract"
	"golang.org/x/sys/windows"
)

var (
	procOpenClipboard           = modUser32.NewProc("OpenClipboard")
	procCloseClipboard          = modUser32.NewProc("CloseClipboard")
	procEmptyClipboard          = modUser32.NewProc("EmptyClipboard")
	procGetClipboardData        = modUser32.NewProc("GetClipboardData")
	procSetClipboardData        = modUser32.NewProc("SetClipboardData")
	procIsClipboardFormatAvail  = modUser32.NewProc("IsClipboardFormatAvailable")
	procGlobalAlloc             = modKernel32.NewProc("GlobalAlloc")
	procGlobalLock              = modKernel32.NewProc("GlobalLock")
	procGlobalUnlock            = modKernel32.NewProc("GlobalUnlock")
	procGlobalSize              = modKernel32.NewProc("GlobalSize")
	procRtlMoveMemoryClipForWin = modKernel32.NewProc("RtlMoveMemory")
)

const (
	cfUnicodeText = 13
	gmemMoveable  = 0x0002
	clipOpenTries = 20
	clipOpenSleep = 15 * time.Millisecond
	clipSizeLimit = 8 << 20
)

// withClipboard opens the clipboard, which is a process-wide lock, and closes
// it whatever the body does. Other applications hold it briefly, so opening is
// retried instead of failing the command on the first refusal.
func withClipboard(body func() (string, error)) (string, error) {
	var lastErr error
	for attempt := 0; attempt < clipOpenTries; attempt++ {
		opened, _, callErr := procOpenClipboard.Call(0)
		if opened != 0 {
			defer procCloseClipboard.Call()
			return body()
		}
		lastErr = callErr
		time.Sleep(clipOpenSleep)
	}
	if lastErr == nil {
		lastErr = errors.New("clipboard is held by another application")
	}
	return "", lastErr
}

func (a *Adapter) ReadClipboard() (string, *contract.Error) {
	available, _, _ := procIsClipboardFormatAvail.Call(cfUnicodeText)
	if available == 0 {
		return "", nil
	}
	text, err := withClipboard(func() (string, error) {
		handle, _, callErr := procGetClipboardData.Call(cfUnicodeText)
		if handle == 0 {
			return "", callErr
		}
		ptr, _, lockErr := procGlobalLock.Call(handle)
		if ptr == 0 {
			return "", lockErr
		}
		defer procGlobalUnlock.Call(handle)
		size, _, _ := procGlobalSize.Call(handle)
		if size == 0 || size > clipSizeLimit {
			return "", nil
		}
		buf := make([]uint16, size/2)
		procRtlMoveMemoryClipForWin.Call(uintptr(unsafe.Pointer(&buf[0])), ptr, size)
		return windows.UTF16ToString(buf), nil
	})
	if err != nil {
		return "", clipboardError("read", err)
	}
	return text, nil
}

func (a *Adapter) WriteClipboard(text string) *contract.Error {
	encoded, err := windows.UTF16FromString(text)
	if err != nil {
		return contract.NewError(contract.CodeInvalidArgs, "clipboard text cannot be encoded as UTF-16", nil)
	}
	bytes := len(encoded) * 2
	_, writeErr := withClipboard(func() (string, error) {
		if cleared, _, callErr := procEmptyClipboard.Call(); cleared == 0 {
			return "", callErr
		}
		handle, _, allocErr := procGlobalAlloc.Call(gmemMoveable, uintptr(bytes))
		if handle == 0 {
			return "", allocErr
		}
		ptr, _, lockErr := procGlobalLock.Call(handle)
		if ptr == 0 {
			return "", lockErr
		}
		procRtlMoveMemoryClipForWin.Call(ptr, uintptr(unsafe.Pointer(&encoded[0])), uintptr(bytes))
		procGlobalUnlock.Call(handle)
		if stored, _, callErr := procSetClipboardData.Call(cfUnicodeText, handle); stored == 0 {
			return "", callErr
		}
		return "", nil
	})
	if writeErr != nil {
		return clipboardError("write", writeErr)
	}
	return nil
}

func clipboardError(step string, err error) *contract.Error {
	mapped := contract.NewError(contract.CodeActionFailed, "clipboard "+step+" failed: "+err.Error(),
		map[string]any{"retryable": true})
	mapped.Disposition = contract.Unsafe()
	return mapped
}
