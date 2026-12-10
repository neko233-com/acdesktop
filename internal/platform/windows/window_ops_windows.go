//go:build windows

package windows

import (
	"fmt"
	"unsafe"

	"github.com/neko233-com/acdesktop/internal/contract"
	"golang.org/x/sys/windows"
)

var (
	procShowWindow      = modUser32.NewProc("ShowWindow")
	procSetForeground   = modUser32.NewProc("SetForegroundWindow")
	procSetWindowPos    = modUser32.NewProc("SetWindowPos")
	procPostMessageW    = modUser32.NewProc("PostMessageW")
	procIsHungAppWindow = modUser32.NewProc("IsHungAppWindow")
	procOpenProcess     = modKernel32.NewProc("OpenProcess")
	procGetExitCodeProc = modKernel32.NewProc("GetExitCodeProcess")
	procCreateProcessW  = modKernel32.NewProc("CreateProcessW")
	procCloseHandle     = modKernel32.NewProc("CloseHandle")
)

const (
	swMinimize = 6
	swMaximize = 3
	swRestore  = 9

	wmClose = 0x0010

	swpNoZOrder   = 0x0004
	swpNoActivate = 0x0010

	processQueryLimited = 0x1000
	processSynchronize  = 0x00100000
	stillActive         = 259
	createNoWindowFlag  = 0x08000000
)

type startupInfo struct {
	cb            uint32
	reserved      *uint16
	desktop       *uint16
	title         *uint16
	x             int32
	y             int32
	xSize         int32
	ySize         int32
	xCountChars   int32
	yCountChars   int32
	fillAttribute uint32
	flags         uint32
	showWindow    uint16
	reserved2     uint16
	reserved3     *byte
	stdInput      uintptr
	stdOutput     uintptr
	stdError      uintptr
}

type processInfo struct {
	process   uintptr
	thread    uintptr
	processID uint32
	threadID  uint32
}

// Focus brings a window to the foreground. A minimized window is restored
// first, because an iconic window cannot take focus.
func (a *Adapter) Focus(hwnd uint64) *contract.Error {
	handle := uintptr(hwnd)
	if !isWindow(handle) {
		return windowGone(hwnd)
	}
	if minimized, _, _ := procIsIconic.Call(handle); minimized != 0 {
		procShowWindow.Call(handle, swRestore)
	}
	if focused, _, _ := procSetForeground.Call(handle); focused == 0 {
		return controlFailed("SetForegroundWindow", hwnd)
	}
	return nil
}

// Place moves and sizes a window in one call. A zero width or height keeps the
// current value, so a caller can move without resizing and the other way round.
func (a *Adapter) Place(hwnd uint64, x, y, width, height int) *contract.Error {
	handle := uintptr(hwnd)
	if !isWindow(handle) {
		return windowGone(hwnd)
	}
	current := windowBounds(handle)
	if width <= 0 {
		width = int(current[2] - current[0])
	}
	if height <= 0 {
		height = int(current[3] - current[1])
	}
	flags := uintptr(swpNoZOrder | swpNoActivate)
	if moved, _, _ := procSetWindowPos.Call(handle, 0, uintptr(x), uintptr(y), uintptr(width), uintptr(height), flags); moved == 0 {
		return controlFailed("SetWindowPos", hwnd)
	}
	return nil
}

// Show applies a window state: minimize, maximize or restore.
func (a *Adapter) Show(hwnd uint64, state string) *contract.Error {
	handle := uintptr(hwnd)
	if !isWindow(handle) {
		return windowGone(hwnd)
	}
	var command uintptr
	switch state {
	case "minimize":
		command = swMinimize
	case "maximize":
		command = swMaximize
	case "restore":
		command = swRestore
	default:
		return contract.NewError(contract.CodeInvalidArgs,
			"window state must be minimize, maximize or restore", map[string]any{"state": state})
	}
	procShowWindow.Call(handle, command)
	return nil
}

// Close asks a window to close with WM_CLOSE, the message a title-bar close
// button sends, so the application can still prompt to save.
func (a *Adapter) CloseWindow(hwnd uint64) *contract.Error {
	handle := uintptr(hwnd)
	if !isWindow(handle) {
		return windowGone(hwnd)
	}
	if hung, _, _ := procIsHungAppWindow.Call(handle); hung != 0 {
		err := contract.NewError(contract.CodeAppUnresponsive, "the window is not answering messages",
			map[string]any{"hwnd": hwnd, "retryable": false})
		err.Disposition = contract.Safe()
		return err
	}
	posted, _, callErr := procPostMessageW.Call(handle, wmClose, 0, 0)
	if posted == 0 {
		err := contract.NewError(contract.CodeActionFailed, "WM_CLOSE was refused: "+callErr.Error(),
			map[string]any{"hwnd": hwnd, "retryable": true})
		err.Disposition = contract.Unsafe()
		return err
	}
	return nil
}

// Launch starts a program and returns its pid. Launching goes through
// CreateProcess so the pid is real; a bare executable name is resolved through
// PATH, and shell verbs such as "https://…" are refused rather than guessed.
func (a *Adapter) Launch(target string, commandArgs []string) (int, *contract.Error) {
	if target == "" {
		return 0, contract.NewError(contract.CodeInvalidArgs, "launch needs a program or a path", nil)
	}
	commandLine := target
	for _, arg := range commandArgs {
		commandLine += " " + quoteArgument(arg)
	}
	line, err := windows.UTF16FromString(commandLine)
	if err != nil {
		return 0, contract.NewError(contract.CodeInvalidArgs, "the command line cannot be encoded", nil)
	}
	startup := startupInfo{cb: uint32(unsafe.Sizeof(startupInfo{})), showWindow: 1}
	var started processInfo
	created, _, callErr := procCreateProcessW.Call(0,
		uintptr(unsafe.Pointer(&line[0])), 0, 0, 0,
		uintptr(createNoWindowFlag), 0, 0,
		uintptr(unsafe.Pointer(&startup)), uintptr(unsafe.Pointer(&started)))
	if created == 0 {
		mapped := contract.NewError(contract.CodeAppNotFound,
			fmt.Sprintf("could not start %q: %s", target, callErr.Error()),
			map[string]any{"target": target, "retryable": false})
		mapped.Disposition = contract.Safe()
		return 0, mapped
	}
	if started.process != 0 {
		procCloseHandle.Call(started.process)
	}
	if started.thread != 0 {
		procCloseHandle.Call(started.thread)
	}
	return int(started.processID), nil
}

func quoteArgument(arg string) string {
	if arg == "" {
		return `""`
	}
	needs := false
	for _, r := range arg {
		if r == ' ' || r == '\t' || r == '"' {
			needs = true
			break
		}
	}
	if !needs {
		return arg
	}
	return `"` + arg + `"`
}

// CloseApp closes every top-level window of a process and reports how many it
// asked to close. It never terminates the process: a save prompt must be able
// to appear.
func (a *Adapter) CloseApp(pid int) (int, *contract.Error) {
	if pid <= 0 {
		return 0, contract.NewError(contract.CodeInvalidArgs, "close-app needs a pid", nil)
	}
	closed := 0
	for _, raw := range enumerateWindows() {
		if int(raw.pid) != pid {
			continue
		}
		if err := a.CloseWindow(uint64(raw.hwnd)); err != nil {
			continue
		}
		closed++
	}
	return closed, nil
}

// Alive reports whether the process behind a pid still exists.
func (a *Adapter) Alive(pid int) bool { return ProcessAlive(pid) }

// ProcessAlive reports whether a pid still exists, which is how a close is
// verified without trusting the dispatch.
func ProcessAlive(pid int) bool {
	handle, _, _ := procOpenProcess.Call(uintptr(processQueryLimited|processSynchronize), 0, uintptr(pid))
	if handle == 0 {
		return false
	}
	defer procCloseHandle.Call(handle)
	var code uint32
	if checked, _, _ := procGetExitCodeProc.Call(handle, uintptr(unsafe.Pointer(&code))); checked == 0 {
		return true
	}
	return code == stillActive
}

func windowGone(hwnd uint64) *contract.Error {
	err := contract.NewError(contract.CodeWindowNotFound, "window no longer exists",
		map[string]any{"hwnd": hwnd, "retryable": false})
	err.Disposition = contract.Safe()
	return err
}

func controlFailed(step string, hwnd uint64) *contract.Error {
	err := contract.NewError(contract.CodeActionFailed, step+" failed",
		map[string]any{"hwnd": hwnd, "retryable": true})
	err.Disposition = contract.Unsafe()
	return err
}
