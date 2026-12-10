//go:build windows

package windows

import (
	"bytes"
	"image"
	"image/png"
	"unsafe"

	"github.com/neko233-com/acdesktop/internal/contract"
	"github.com/neko233-com/acdesktop/internal/tree"
	"golang.org/x/sys/windows"
)

var (
	procGetWindowDC     = modUser32.NewProc("GetWindowDC")
	procReleaseDC       = modUser32.NewProc("ReleaseDC")
	procPrintWindow     = modUser32.NewProc("PrintWindow")
	procGetDIBits       = modGdi32.NewProc("GetDIBits")
	procCreateCompatDC  = modGdi32.NewProc("CreateCompatibleDC")
	procCreateCompatBmp = modGdi32.NewProc("CreateCompatibleBitmap")
	procSelectObject    = modGdi32.NewProc("SelectObject")
	procDeleteObject    = modGdi32.NewProc("DeleteObject")
	procDeleteDC        = modGdi32.NewProc("DeleteDC")
	procBitBlt          = modGdi32.NewProc("BitBlt")

	modGdi32 = windows.NewLazySystemDLL("gdi32.dll")
)

const (
	printWindowFullContent = 0x00000002
	bottomUpDIB            = 0
	captureSizeLimit       = 64 << 20
)

type bitmaskHeader struct {
	size          uint32
	width         int32
	height        int32
	planes        uint16
	bitCount      uint16
	compression   uint32
	sizeImage     uint32
	xPelsPerMeter int32
	yPelsPerMeter int32
	clrUsed       uint32
	clrImportant  uint32
}

// Capture rasterizes one window to PNG. PrintWindow asks the window to render
// itself, which works while it is covered; the screen copy is the fallback for
// windows that refuse to paint off-screen.
func (a *Adapter) Capture(hwnd uint64) ([]byte, tree.Bounds, *contract.Error) {
	if !isWindow(uintptr(hwnd)) {
		return nil, tree.Bounds{}, contract.NewError(contract.CodeWindowNotFound, "window does not exist",
			map[string]any{"hwnd": hwnd, "retryable": false})
	}
	raw := windowBounds(uintptr(hwnd))
	bounds := tree.Bounds{X: int(raw[0]), Y: int(raw[1]), Width: int(raw[2] - raw[0]), Height: int(raw[3] - raw[1])}
	if bounds.Width <= 1 || bounds.Height <= 1 {
		return nil, bounds, contract.NewError(contract.CodeActionFailed, "window has no drawable area",
			map[string]any{"hwnd": hwnd, "retryable": false})
	}
	if bounds.Width*bounds.Height*4 > captureSizeLimit {
		return nil, bounds, contract.NewError(contract.CodeInvalidArgs, "window is too large to capture as one image",
			map[string]any{"bounds": bounds, "retryable": false})
	}

	pixels, captureErr := rasterize(uintptr(hwnd), bounds.Width, bounds.Height)
	if captureErr != nil {
		return nil, bounds, captureErr
	}
	img := &image.RGBA{Pix: pixels, Stride: bounds.Width * 4, Rect: image.Rect(0, 0, bounds.Width, bounds.Height)}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, bounds, contract.NewError(contract.CodeInternal, "encoding the capture failed: "+err.Error(), nil)
	}
	return buf.Bytes(), bounds, nil
}

func rasterize(hwnd uintptr, width, height int) ([]byte, *contract.Error) {
	windowDC, _, _ := procGetWindowDC.Call(hwnd)
	if windowDC == 0 {
		return nil, captureError("GetWindowDC")
	}
	defer procReleaseDC.Call(hwnd, windowDC)

	memoryDC, _, _ := procCreateCompatDC.Call(windowDC)
	if memoryDC == 0 {
		return nil, captureError("CreateCompatibleDC")
	}
	defer procDeleteDC.Call(memoryDC)

	bitmap, _, _ := procCreateCompatBmp.Call(windowDC, uintptr(width), uintptr(height))
	if bitmap == 0 {
		return nil, captureError("CreateCompatibleBitmap")
	}
	defer procDeleteObject.Call(bitmap)

	if previous, _, _ := procSelectObject.Call(memoryDC, bitmap); previous != 0 {
		defer procSelectObject.Call(memoryDC, previous)
	}

	painted, _, _ := procPrintWindow.Call(hwnd, memoryDC, printWindowFullContent)
	if painted == 0 {
		const srcCopy = 0x00CC0020
		if copied, _, _ := procBitBlt.Call(memoryDC, 0, 0, uintptr(width), uintptr(height), windowDC, 0, 0, srcCopy); copied == 0 {
			return nil, captureError("BitBlt")
		}
	}

	header := bitmaskHeader{
		size:        uint32(unsafe.Sizeof(bitmaskHeader{})),
		width:       int32(width),
		height:      int32(height),
		planes:      1,
		bitCount:    32,
		compression: 0,
	}
	pixels := make([]byte, width*height*4)
	lines, _, _ := procGetDIBits.Call(memoryDC, bitmap, 0, uintptr(height),
		uintptr(unsafe.Pointer(&pixels[0])), uintptr(unsafe.Pointer(&header)), bottomUpDIB)
	if lines == 0 {
		return nil, captureError("GetDIBits")
	}

	// A bottom-up DIB puts the last screen row first and orders channels BGRA.
	rowBytes := width * 4
	flipped := make([]byte, len(pixels))
	for y := 0; y < height; y++ {
		src := pixels[(height-1-y)*rowBytes : (height-y)*rowBytes]
		dst := flipped[y*rowBytes : (y+1)*rowBytes]
		for x := 0; x < width; x++ {
			dst[x*4+0] = src[x*4+2]
			dst[x*4+1] = src[x*4+1]
			dst[x*4+2] = src[x*4+0]
			dst[x*4+3] = 0xFF
		}
	}
	return flipped, nil
}

func captureError(step string) *contract.Error {
	return contract.NewError(contract.CodeActionFailed, "window capture failed at "+step,
		map[string]any{"retryable": true})
}
