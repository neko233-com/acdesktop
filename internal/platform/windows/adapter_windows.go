//go:build windows

package windows

import (
	"fmt"
	"sort"
	"strings"
	"unsafe"

	"github.com/neko233-com/acdesktop/internal/contract"
	"github.com/neko233-com/acdesktop/internal/platform"
	"github.com/neko233-com/acdesktop/internal/tree"
)

type Adapter struct{}

func New() platform.Adapter { return &Adapter{} }

func (a *Adapter) Name() string { return "windows" }

func (a *Adapter) Status() map[string]any {
	_, err := automation()
	surfaces := []string{"window", "snapshot", "find", "get", "click", "type", "clipboard", "screenshot", "wait", "launch", "window-control", "session"}
	status := map[string]any{
		"platform":           "windows",
		"accessibility":      err == nil,
		"accessibility_api":  "UI Automation (COM, no cgo)",
		"supported_surfaces": surfaces,
		"ref_identity":       "role+native_id+name counted over one complete window read",
	}
	if err != nil {
		status["accessibility_error"] = err.Error()
	}
	return status
}

func (a *Adapter) Apps() ([]platform.App, error) {
	type bucket struct {
		app  platform.App
		seen map[string]bool
	}
	buckets := map[int]*bucket{}
	for _, raw := range enumerateWindows() {
		if !raw.visible {
			continue
		}
		path := processImagePath(raw.pid)
		name := executableName(path)
		if name == "" {
			name = fmt.Sprintf("pid-%d", raw.pid)
		}
		entry, ok := buckets[int(raw.pid)]
		if !ok {
			entry = &bucket{
				app:  platform.App{Name: name, PID: int(raw.pid), Executable: path},
				seen: map[string]bool{},
			}
			buckets[int(raw.pid)] = entry
		}
		if !entry.seen[raw.title] {
			entry.seen[raw.title] = true
			entry.app.Windows++
		}
	}
	apps := make([]platform.App, 0, len(buckets))
	for _, entry := range buckets {
		apps = append(apps, entry.app)
	}
	sort.Slice(apps, func(i, j int) bool {
		if apps[i].Name == apps[j].Name {
			return apps[i].PID < apps[j].PID
		}
		return apps[i].Name < apps[j].Name
	})
	return apps, nil
}

func (a *Adapter) Windows() ([]platform.WindowInfo, error) {
	raw := enumerateWindows()
	out := make([]platform.WindowInfo, 0, len(raw))
	for _, win := range raw {
		out = append(out, platform.WindowInfo{
			ID:      uint64(win.hwnd),
			Title:   win.title,
			App:     executableName(processImagePath(win.pid)),
			PID:     int(win.pid),
			Bounds:  tree.Bounds{X: int(win.bounds[0]), Y: int(win.bounds[1]), Width: int(win.bounds[2] - win.bounds[0]), Height: int(win.bounds[3] - win.bounds[1])},
			Focused: win.foreground,
			Visible: win.visible,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].App == out[j].App {
			return out[i].Title < out[j].Title
		}
		return out[i].App < out[j].App
	})
	return out, nil
}

func (a *Adapter) ResolveWindow(app string, pid int, hwnd uint64) (*platform.WindowInfo, *contract.Error) {
	if hwnd != 0 {
		if !isWindow(uintptr(hwnd)) {
			return nil, contract.NewError(contract.CodeWindowNotFound, fmt.Sprintf("window %d does not exist", hwnd),
				map[string]any{"hwnd": hwnd, "retryable": false})
		}
		raw := rawWindow{hwnd: uintptr(hwnd), title: windowTitle(uintptr(hwnd)), pid: windowPID(uintptr(hwnd)), bounds: windowBounds(uintptr(hwnd))}
		return windowInfo(raw), nil
	}

	all, err := a.Windows()
	if err != nil {
		return nil, contract.NewError(contract.CodeInternal, "enumerating windows failed: "+err.Error(), nil)
	}
	name := strings.ToLower(strings.TrimSuffix(app, ".exe"))
	candidates := make([]platform.WindowInfo, 0, len(all))
	for _, win := range all {
		if pid != 0 && win.PID != pid {
			continue
		}
		if name != "" && strings.ToLower(strings.TrimSuffix(win.App, ".exe")) != name {
			continue
		}
		if win.Title == "" {
			continue
		}
		candidates = append(candidates, win)
	}
	if len(candidates) == 0 {
		target := app
		if pid != 0 {
			target = fmt.Sprintf("pid %d", pid)
		}
		code := contract.CodeAppNotFound
		if pid != 0 || name != "" {
			code = contract.CodeWindowNotFound
		}
		return nil, contract.NewError(code, "no visible window matches "+target,
			map[string]any{"app": app, "pid": pid, "retryable": false})
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		areaI := candidates[i].Bounds.Width * candidates[i].Bounds.Height
		areaJ := candidates[j].Bounds.Width * candidates[j].Bounds.Height
		if candidates[i].Focused != candidates[j].Focused {
			return candidates[i].Focused
		}
		return areaI > areaJ
	})
	chosen := candidates[0]
	return &chosen, nil
}

func windowInfo(raw rawWindow) *platform.WindowInfo {
	return &platform.WindowInfo{
		ID:      uint64(raw.hwnd),
		Title:   raw.title,
		App:     executableName(processImagePath(raw.pid)),
		PID:     int(raw.pid),
		Bounds:  tree.Bounds{X: int(raw.bounds[0]), Y: int(raw.bounds[1]), Width: int(raw.bounds[2] - raw.bounds[0]), Height: int(raw.bounds[3] - raw.bounds[1])},
		Focused: raw.foreground,
		Visible: raw.visible,
	}
}

func (a *Adapter) Observe(hwnd uint64, opts platform.ObserveOptions) (*tree.Node, bool, error) {
	return observe(uintptr(hwnd), opts)
}

func (a *Adapter) Close() {}

func (a *Adapter) Release(root *tree.Node) {
	automationMu.Lock()
	defer automationMu.Unlock()
	releaseTree(root)
}

func setFocus(elem comPtr) error {
	_, err := comCall(elem, elemSetFocus)
	return err
}

// Act lands a semantic action. Only when no accessibility path exists and the
// caller asked for headed input does it synthesize physical input.
func (a *Adapter) Act(n *tree.Node, act platform.Action) (contract.Disposition, *contract.Error) {
	if n == nil || n.Handle == nil {
		return contract.Safe(), contract.NewError(contract.CodeStaleRef, "node is not live", map[string]any{"kind": "no_handle", "retryable": false})
	}
	automationMu.Lock()
	defer automationMu.Unlock()

	switch act.Kind {
	case platform.ActionClick:
		if pattern := elemPattern(n.Handle, patternInvoke); pattern != nil {
			defer comRelease(pattern)
			if _, err := comCall(pattern, 3); err != nil {
				return contract.Unsafe(), actionFailed("invoke", err)
			}
			return delivered(contract.DeliveredUnverified), nil
		}
		if n.Role == "checkbox" {
			return a.toggle(n.Handle)
		}
		if n.Role == "radiobutton" || n.Role == "tabitem" || n.Role == "listitem" || n.Role == "dataitem" {
			if pattern := elemPattern(n.Handle, patternSelectionItem); pattern != nil {
				defer comRelease(pattern)
				if _, err := comCall(pattern, 3); err != nil {
					return contract.Unsafe(), actionFailed("select", err)
				}
				return delivered(contract.DeliveredUnverified), nil
			}
		}
		if act.Headed {
			return a.headedClick(n)
		}
		return contract.Safe(), contract.NewError(contract.CodeActionNotSupported,
			"no semantic click path for this element; pass --headed to synthesize a physical click",
			map[string]any{"role": n.Role, "retryable": false})

	case platform.ActionToggle:
		return a.toggle(n.Handle)

	case platform.ActionSelect:
		pattern := elemPattern(n.Handle, patternSelectionItem)
		if pattern == nil {
			return contract.Safe(), contract.NewError(contract.CodeActionNotSupported, "element has no selection item pattern",
				map[string]any{"role": n.Role, "retryable": false})
		}
		defer comRelease(pattern)
		if _, err := comCall(pattern, 3); err != nil {
			return contract.Unsafe(), actionFailed("select", err)
		}
		return delivered(contract.DeliveredUnverified), nil

	case platform.ActionExpand, platform.ActionCollapse:
		pattern := elemPattern(n.Handle, patternExpandCollapse)
		if pattern == nil {
			return contract.Safe(), contract.NewError(contract.CodeActionNotSupported, "element has no expand/collapse pattern",
				map[string]any{"role": n.Role, "retryable": false})
		}
		defer comRelease(pattern)
		slot := 3
		if act.Kind == platform.ActionCollapse {
			slot = 4
		}
		if _, err := comCall(pattern, slot); err != nil {
			return contract.Unsafe(), actionFailed(string(act.Kind), err)
		}
		return delivered(contract.DeliveredUnverified), nil

	case platform.ActionSetValue:
		value := elemPattern(n.Handle, patternValue)
		if value == nil {
			return contract.Safe(), contract.NewError(contract.CodeActionNotSupported, "element has no value pattern; use type with --headed",
				map[string]any{"role": n.Role, "retryable": false})
		}
		defer comRelease(value)
		if err := setPatternValue(value, act.Text); err != nil {
			return contract.Unsafe(), actionFailed("set-value", err)
		}
		return delivered(contract.DeliveredVerified), nil

	case platform.ActionFocus:
		if err := setFocus(n.Handle); err != nil {
			return contract.Unsafe(), actionFailed("focus", err)
		}
		return delivered(contract.DeliveredUnverified), nil

	case platform.ActionScroll:
		pattern := elemPattern(n.Handle, patternScrollItem)
		if pattern == nil {
			return contract.Safe(), contract.NewError(contract.CodeActionNotSupported, "element has no scroll item pattern",
				map[string]any{"role": n.Role, "retryable": false})
		}
		defer comRelease(pattern)
		if _, err := comCall(pattern, 3); err != nil {
			return contract.Unsafe(), actionFailed("scroll-into-view", err)
		}
		return delivered(contract.DeliveredUnverified), nil
	}
	return contract.Safe(), contract.NewError(contract.CodeInvalidArgs, "unknown action "+string(act.Kind), nil)
}

func (a *Adapter) toggle(elem comPtr) (contract.Disposition, *contract.Error) {
	pattern := elemPattern(elem, patternToggle)
	if pattern == nil {
		return contract.Safe(), contract.NewError(contract.CodeActionNotSupported, "element has no toggle pattern",
			map[string]any{"retryable": false})
	}
	defer comRelease(pattern)
	if _, err := comCall(pattern, 3); err != nil {
		return contract.Unsafe(), actionFailed("toggle", err)
	}
	var state int32
	_, readErr := comCall(pattern, 4, uintptr(unsafe.Pointer(&state)))
	if readErr != nil {
		return contract.Unsafe(), actionFailed("toggle state readback", readErr)
	}
	return contract.Disposition{Delivery: contract.DeliveredVerified, Retry: contract.RetryUnsafe}, nil
}

func (a *Adapter) headedClick(n *tree.Node) (contract.Disposition, *contract.Error) {
	if n.Bounds == nil {
		return contract.Safe(), contract.NewError(contract.CodeActionFailed, "element has no bounds for a physical click",
			map[string]any{"retryable": false})
	}
	if err := setFocus(n.Handle); err != nil {
		return contract.Safe(), actionFailed("focus before physical click", err)
	}
	x := int32(n.Bounds.X + n.Bounds.Width/2)
	y := int32(n.Bounds.Y + n.Bounds.Height/2)
	if err := clickAt(x, y); err != nil {
		return contract.Unsafe(), actionFailed("physical click", err)
	}
	return delivered(contract.DeliveredUnverified), nil
}

func (a *Adapter) Read(n *tree.Node, fields []string) (map[string]any, *contract.Error) {
	if n == nil || n.Handle == nil {
		return nil, contract.NewError(contract.CodeStaleRef, "node is not live", map[string]any{"kind": "no_handle", "retryable": false})
	}
	automationMu.Lock()
	defer automationMu.Unlock()

	out := map[string]any{}
	if len(fields) == 0 {
		fields = []string{"role", "name", "value", "enabled", "bounds", "native_id"}
	}
	for _, field := range fields {
		switch field {
		case "role":
			out["role"] = roleName(elemInt32(n.Handle, elemGetCurrentControlType))
		case "name":
			out["name"] = elemString(n.Handle, elemGetCurrentName)
		case "native_id":
			out["native_id"] = elemString(n.Handle, elemGetCurrentAutomationID)
		case "class":
			out["class"] = elemString(n.Handle, elemGetCurrentClassName)
		case "description":
			out["description"] = elemString(n.Handle, elemGetCurrentHelpText)
		case "value":
			out["value"] = elemValue(n.Handle)
		case "enabled":
			out["enabled"] = elemBool(n.Handle, elemGetCurrentIsEnabled)
		case "focused":
			out["focused"] = elemBool(n.Handle, elemGetCurrentHasKeyboardFocus)
		case "offscreen":
			out["offscreen"] = elemBool(n.Handle, elemGetCurrentIsOffscreen)
		case "bounds":
			out["bounds"] = elemBounds(n.Handle)
		case "pid":
			out["pid"] = int(elemInt32(n.Handle, elemGetCurrentProcessID))
		}
	}
	return out, nil
}

func delivered(delivery string) contract.Disposition {
	return contract.Disposition{Delivery: delivery, Retry: contract.RetryUnsafe}
}

func actionFailed(step string, err error) *contract.Error {
	e := contract.NewError(contract.CodeActionFailed, step+" failed: "+err.Error(), map[string]any{"retryable": false})
	e.Disposition = contract.Unsafe()
	return e
}
