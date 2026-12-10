//go:build windows

package windows

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	procEnumWindows            = modUser32.NewProc("EnumWindows")
	procGetWindowTextLengthW   = modUser32.NewProc("GetWindowTextLengthW")
	procGetWindowTextW         = modUser32.NewProc("GetWindowTextW")
	procGetClassNameW          = modUser32.NewProc("GetClassNameW")
	procIsWindowVisible        = modUser32.NewProc("IsWindowVisible")
	procIsIconic               = modUser32.NewProc("IsIconic")
	procGetWindowRect          = modUser32.NewProc("GetWindowRect")
	procGetWindowThreadProcess = modUser32.NewProc("GetWindowThreadProcessId")
	procGetForegroundWindow    = modUser32.NewProc("GetForegroundWindow")
	procGetAncestor            = modUser32.NewProc("GetAncestor")
	procGetWindowLongW         = modUser32.NewProc("GetWindowLongW")
	procGetWindow              = modUser32.NewProc("GetWindow")
	procIsWindow               = modUser32.NewProc("IsWindow")

	modKernel32                    = windows.NewLazySystemDLL("kernel32.dll")
	procQueryFullProcessImageNameW = modKernel32.NewProc("QueryFullProcessImageNameW")
)

const (
	gwlExStyle        = uintptr(0xFFFFFFEC)
	wsExToolWindow    = 0x00000080
	wsExAppWindow     = 0x00040000
	wsExNoActivate    = 0x08000000
	gwOwner           = 4
	gaRoot            = 2
	processQueryLimit = 0x1000
)

type rawWindow struct {
	hwnd       uintptr
	title      string
	class      string
	pid        uint32
	bounds     [4]int32
	visible    bool
	minimized  bool
	foreground bool
}

func windowTitle(hwnd uintptr) string {
	length, _, _ := procGetWindowTextLengthW.Call(hwnd)
	if length == 0 {
		return ""
	}
	buf := make([]uint16, length+1)
	procGetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return windows.UTF16ToString(buf)
}

func windowClass(hwnd uintptr) string {
	buf := make([]uint16, 256)
	n, _, _ := procGetClassNameW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if n == 0 {
		return ""
	}
	return windows.UTF16ToString(buf[:n])
}

func windowPID(hwnd uintptr) uint32 {
	var pid uint32
	procGetWindowThreadProcess.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	return pid
}

func windowBounds(hwnd uintptr) [4]int32 {
	var r [4]int32
	procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&r[0])))
	return r
}

func enumerateWindows() []rawWindow {
	foreground, _, _ := procGetForegroundWindow.Call()
	windowsFound := make([]rawWindow, 0, 64)
	callback := windows.NewCallback(func(hwnd uintptr, _ uintptr) uintptr {
		title := windowTitle(hwnd)
		if title == "" {
			return 1
		}
		class := windowClass(hwnd)
		if shellChrome(class) {
			return 1
		}
		exStyle, _, _ := procGetWindowLongW.Call(hwnd, uintptr(gwlExStyle))
		style := uint32(exStyle)
		if style&wsExToolWindow != 0 || style&wsExNoActivate != 0 {
			return 1
		}
		if owner, _, _ := procGetWindow.Call(hwnd, uintptr(gwOwner)); owner != 0 && style&wsExAppWindow == 0 {
			return 1
		}
		visible, _, _ := procIsWindowVisible.Call(hwnd)
		minimized, _, _ := procIsIconic.Call(hwnd)
		bounds := windowBounds(hwnd)
		if visible == 0 {
			return 1
		}
		if bounds[2]-bounds[0] <= 1 || bounds[3]-bounds[1] <= 1 {
			return 1
		}
		windowsFound = append(windowsFound, rawWindow{
			hwnd:       hwnd,
			title:      title,
			class:      class,
			pid:        windowPID(hwnd),
			bounds:     bounds,
			visible:    true,
			minimized:  minimized != 0,
			foreground: hwnd == foreground,
		})
		return 1
	})
	procEnumWindows.Call(callback, 0)
	return windowsFound
}

// shellChrome reports windows that belong to the shell or to an input method
// rather than to an application the user works in.
func shellChrome(class string) bool {
	switch class {
	case "Default IME", "MSCTFIME UI", "IME", "HiddenWindow", "DWM Notification Window",
		"SysShadow", "Progman", "WorkerW", "Shell_TrayWnd", "Shell_SecondaryTrayWnd",
		"TaskListThumbnailWnd", "ForegroundStaging":
		return true
	}
	for _, prefix := range []string{"GDI+ Window", "NVContainer"} {
		if len(class) >= len(prefix) && class[:len(prefix)] == prefix {
			return true
		}
	}
	return false
}

func rootWindow(hwnd uintptr) uintptr {
	root, _, _ := procGetAncestor.Call(hwnd, uintptr(gaRoot))
	if root == 0 {
		return hwnd
	}
	return root
}

func isWindow(hwnd uintptr) bool {
	ok, _, _ := procIsWindow.Call(hwnd)
	return ok != 0
}

func processImagePath(pid uint32) string {
	handle, err := windows.OpenProcess(processQueryLimit, false, pid)
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(handle)
	buf := make([]uint16, windows.MAX_PATH)
	size := uint32(len(buf))
	if err := windows.QueryFullProcessImageName(handle, 0, &buf[0], &size); err != nil {
		return ""
	}
	return windows.UTF16ToString(buf[:size])
}

func executableName(path string) string {
	for i := len(path) - 1; i >= 0; i-- {
		if path[i] == '\\' || path[i] == '/' {
			return path[i+1:]
		}
	}
	return path
}
