package commands

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/neko233-com/acdesktop/internal/args"
	"github.com/neko233-com/acdesktop/internal/contract"
	"github.com/neko233-com/acdesktop/internal/platform"
	"github.com/neko233-com/acdesktop/internal/state"
)

// ScreenshotCommand writes one PNG of a window and reports where it landed.
func ScreenshotCommand(ctx *Context, f *args.Flags) contract.Envelope {
	win, winErr := targetWindow(ctx, f)
	if winErr != nil {
		return contract.Failure("screenshot", winErr)
	}
	capturer, captureCapability := platform.CapturerOf(ctx.Adapter)
	if captureCapability != nil {
		return contract.Failure("screenshot", captureCapability)
	}
	image, bounds, captureErr := capturer.Capture(win.ID)
	if captureErr != nil {
		return contract.Failure("screenshot", captureErr)
	}
	path, pathErr := capturePath(f.Str("out"), win)
	if pathErr != nil {
		return contract.Failure("screenshot", contract.NewError(contract.CodeInvalidArgs,
			"the output path is unusable: "+pathErr.Error(), map[string]any{"out": f.Str("out")}))
	}
	if err := os.WriteFile(path, image, 0o644); err != nil {
		return contract.Failure("screenshot", contract.NewError(contract.CodeInternal,
			"writing the capture failed: "+err.Error(), map[string]any{"out": path}))
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		absolute = path
	}
	return contract.Success("screenshot", map[string]any{
		"app":     win.App,
		"window":  win.Title,
		"path":    absolute,
		"bounds":  bounds,
		"bytes":   len(image),
		"format":  "png",
		"hwnd":    win.ID,
		"focused": win.Focused,
	})
}

func capturePath(requested string, win *platform.WindowInfo) (string, error) {
	if requested != "" {
		dir := filepath.Dir(requested)
		if dir != "" && dir != "." {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return "", err
			}
		}
		return requested, nil
	}
	dir, err := state.CapturesDir()
	if err != nil {
		return "", err
	}
	app := strings.TrimSuffix(win.App, ".exe")
	if app == "" {
		app = "window"
	}
	return filepath.Join(dir, fmt.Sprintf("%s-%d.png", sanitize(app), win.ID)), nil
}

func sanitize(name string) string {
	replaced := strings.Map(func(r rune) rune {
		switch r {
		case '\\', '/', ':', '*', '?', '"', '<', '>', '|', ' ':
			return '-'
		}
		return r
	}, name)
	return strings.Trim(replaced, "-")
}
