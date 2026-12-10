package platform

import (
	"github.com/neko233-com/acdesktop/internal/contract"
)

// Launcher is implemented by adapters that can start a process.
type Launcher interface {
	Launch(target string, args []string) (int, *contract.Error)
}

// WindowController is implemented by adapters that can move, size, show or
// close a top-level window without synthesizing input.
type WindowController interface {
	Focus(hwnd uint64) *contract.Error
	Place(hwnd uint64, x, y, width, height int) *contract.Error
	Show(hwnd uint64, state string) *contract.Error
	CloseWindow(hwnd uint64) *contract.Error
}

// AppCloser is implemented by adapters that can ask an application to close and
// can say whether it actually exited.
type AppCloser interface {
	CloseApp(pid int) (int, *contract.Error)
	Alive(pid int) bool
}

func AppCloserOf(a Adapter) (AppCloser, *contract.Error) {
	closer, ok := a.(AppCloser)
	if !ok {
		return nil, NotSupported("closing applications")
	}
	return closer, nil
}

func LauncherOf(a Adapter) (Launcher, *contract.Error) {
	launcher, ok := a.(Launcher)
	if !ok {
		return nil, NotSupported("launching applications")
	}
	return launcher, nil
}

func WindowControllerOf(a Adapter) (WindowController, *contract.Error) {
	controller, ok := a.(WindowController)
	if !ok {
		return nil, NotSupported("controlling windows")
	}
	return controller, nil
}
