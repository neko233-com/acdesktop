package platform

import (
	"github.com/neko233-com/acdesktop/internal/contract"
	"github.com/neko233-com/acdesktop/internal/tree"
)

// Capturer is implemented by adapters that can rasterize a window.
type Capturer interface {
	Capture(hwnd uint64) ([]byte, tree.Bounds, *contract.Error)
}

// Clipboard is implemented by adapters that can read and write the text
// clipboard. A platform without it answers PLATFORM_NOT_SUPPORTED instead of
// pretending the clipboard is empty.
type Clipboard interface {
	ReadClipboard() (string, *contract.Error)
	WriteClipboard(text string) *contract.Error
}

func CapturerOf(a Adapter) (Capturer, *contract.Error) {
	capturer, ok := a.(Capturer)
	if !ok {
		return nil, NotSupported("window capture")
	}
	return capturer, nil
}

func ClipboardOf(a Adapter) (Clipboard, *contract.Error) {
	board, ok := a.(Clipboard)
	if !ok {
		return nil, NotSupported("clipboard")
	}
	return board, nil
}
