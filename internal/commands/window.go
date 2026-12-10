package commands

import (
	"strings"
	"time"

	"github.com/neko233-com/acdesktop/internal/args"
	"github.com/neko233-com/acdesktop/internal/contract"
	"github.com/neko233-com/acdesktop/internal/platform"
	"github.com/neko233-com/acdesktop/internal/tree"
)

// FocusWindow brings a window to the foreground without synthesizing input.
func FocusWindow(ctx *Context, f *args.Flags) contract.Envelope {
	return controlWindow(ctx, f, "focus-window", func(controller platform.WindowController, win *platform.WindowInfo) (map[string]any, *contract.Error) {
		if err := controller.Focus(win.ID); err != nil {
			return nil, err
		}
		return map[string]any{"state": "focused"}, nil
	})
}

func MoveWindow(ctx *Context, f *args.Flags) contract.Envelope {
	return controlWindow(ctx, f, "move-window", func(controller platform.WindowController, win *platform.WindowInfo) (map[string]any, *contract.Error) {
		if !f.Has("x") && !f.Has("y") {
			return nil, mustArgs("move-window needs --x and/or --y")
		}
		x := f.Int("x", win.Bounds.X)
		y := f.Int("y", win.Bounds.Y)
		if err := controller.Place(win.ID, x, y, 0, 0); err != nil {
			return nil, err
		}
		return map[string]any{"bounds": tree.Bounds{X: x, Y: y, Width: win.Bounds.Width, Height: win.Bounds.Height}}, nil
	})
}

func ResizeWindow(ctx *Context, f *args.Flags) contract.Envelope {
	return controlWindow(ctx, f, "resize-window", func(controller platform.WindowController, win *platform.WindowInfo) (map[string]any, *contract.Error) {
		width := f.Int("width", 0)
		height := f.Int("height", 0)
		if width <= 0 && height <= 0 {
			return nil, mustArgs("resize-window needs --width and/or --height")
		}
		if width <= 0 {
			width = win.Bounds.Width
		}
		if height <= 0 {
			height = win.Bounds.Height
		}
		if err := controller.Place(win.ID, win.Bounds.X, win.Bounds.Y, width, height); err != nil {
			return nil, err
		}
		return map[string]any{"bounds": tree.Bounds{X: win.Bounds.X, Y: win.Bounds.Y, Width: width, Height: height}}, nil
	})
}

func MinimizeWindow(ctx *Context, f *args.Flags) contract.Envelope {
	return windowState(ctx, f, "minimize")
}

func MaximizeWindow(ctx *Context, f *args.Flags) contract.Envelope {
	return windowState(ctx, f, "maximize")
}

func RestoreWindow(ctx *Context, f *args.Flags) contract.Envelope {
	return windowState(ctx, f, "restore")
}

func windowState(ctx *Context, f *args.Flags, state string) contract.Envelope {
	return controlWindow(ctx, f, state, func(controller platform.WindowController, win *platform.WindowInfo) (map[string]any, *contract.Error) {
		if err := controller.Show(win.ID, state); err != nil {
			return nil, err
		}
		return map[string]any{"state": state}, nil
	})
}

func CloseWindow(ctx *Context, f *args.Flags) contract.Envelope {
	return controlWindow(ctx, f, "close-window", func(controller platform.WindowController, win *platform.WindowInfo) (map[string]any, *contract.Error) {
		if err := controller.CloseWindow(win.ID); err != nil {
			return nil, err
		}
		return map[string]any{"state": "close_requested"}, nil
	})
}

func controlWindow(ctx *Context, f *args.Flags, command string, apply func(platform.WindowController, *platform.WindowInfo) (map[string]any, *contract.Error)) contract.Envelope {
	win, winErr := targetWindow(ctx, f)
	if winErr != nil {
		return contract.Failure(command, winErr)
	}
	controller, capability := platform.WindowControllerOf(ctx.Adapter)
	if capability != nil {
		return contract.Failure(command, capability)
	}
	detail, applyErr := apply(controller, win)
	if applyErr != nil {
		return contract.Failure(command, applyErr)
	}
	data := windowData(win)
	for key, value := range detail {
		data[key] = value
	}
	return contract.Success(command, data)
}

// LaunchApp starts a program and, with --wait, returns the first window that
// belongs to it, so the caller gets something observable instead of a pid.
func LaunchApp(ctx *Context, f *args.Flags) contract.Envelope {
	launcher, capability := platform.LauncherOf(ctx.Adapter)
	if capability != nil {
		return contract.Failure("launch", capability)
	}
	target := f.Str("program")
	if target == "" && len(f.Pos) > 0 {
		target = f.Pos[0]
	}
	if target == "" {
		return contract.Failure("launch", mustArgs("launch needs a program or path"))
	}
	pid, launchErr := launcher.Launch(target, strings.Fields(f.Str("args")))
	if launchErr != nil {
		return contract.Failure("launch", launchErr)
	}
	data := map[string]any{"target": target, "pid": pid}
	if !f.Bool("wait") {
		return contract.Success("launch", data)
	}
	deadline := time.Now().Add(ctx.timeout(f.Int("timeout-ms", 0)))
	for {
		if win := windowForPID(ctx, pid); win != nil {
			data["window"] = win
			data["hwnd"] = win.ID
			data["title"] = win.Title
			return contract.Success("launch", data)
		}
		if time.Now().After(deadline) {
			return contract.Success("launch", data)
		}
		time.Sleep(waitInterval)
	}
}

func windowForPID(ctx *Context, pid int) *platform.WindowInfo {
	list, err := ctx.Adapter.Windows()
	if err != nil {
		return nil
	}
	for index := range list {
		if list[index].PID == pid {
			return &list[index]
		}
	}
	return nil
}

// CloseApp asks every window of an application to close, then reports whether
// the process is still alive. It never kills the process.
func CloseApp(ctx *Context, f *args.Flags) contract.Envelope {
	closer, capability := platform.AppCloserOf(ctx.Adapter)
	if capability != nil {
		return contract.Failure("close-app", capability)
	}
	win, winErr := targetWindow(ctx, f)
	if winErr != nil {
		return contract.Failure("close-app", winErr)
	}
	closed, closeErr := closer.CloseApp(win.PID)
	if closeErr != nil {
		return contract.Failure("close-app", closeErr)
	}
	alive := closer.Alive(win.PID)
	return contract.Success("close-app", map[string]any{
		"app":           win.App,
		"pid":           win.PID,
		"windows":       closed,
		"state":         closeState(alive),
		"still_running": alive,
		"note":          "WM_CLOSE is a request: a window with unsaved work stays open",
	})
}

func closeState(alive bool) string {
	if alive {
		return "close_requested"
	}
	return "closed"
}
