package commands

import (
	"fmt"
	"io"
	"time"

	"github.com/neko233-com/acdesktop/internal/contract"
	"github.com/neko233-com/acdesktop/internal/platform"
	"github.com/neko233-com/acdesktop/internal/refs"
	"github.com/neko233-com/acdesktop/internal/tree"
)

type Context struct {
	Adapter   platform.Adapter
	Namespace string
	Headed    bool
	// Stdin carries batch input when no file is named.
	Stdin io.Reader
}

const Version = "2.8.0"

const (
	defaultTimeout = 5 * time.Second
	defaultBudget  = 8000
)

func (c *Context) timeout(ms int) time.Duration {
	if ms <= 0 {
		return defaultTimeout
	}
	return time.Duration(ms) * time.Millisecond
}

func observeWindow(ctx *Context, win *platform.WindowInfo, depth, budget int, timeout time.Duration) (*tree.Node, bool, *contract.Error) {
	root, complete, err := ctx.Adapter.Observe(win.ID, platform.ObserveOptions{
		MaxDepth: depth,
		Budget:   budget,
		Deadline: time.Now().Add(timeout),
	})
	if err != nil {
		mapped := contract.NewError(contract.CodeInternal, "reading the accessibility tree failed: "+err.Error(),
			map[string]any{"hwnd": win.ID, "retryable": true})
		mapped.PlatformDetail = err.Error()
		return nil, false, mapped
	}
	return root, complete, nil
}

// resolveTarget re-identifies a ref over one complete read of its window and
// returns that read so the caller can Release it.
func resolveTarget(ctx *Context, ref string) (*platform.WindowInfo, *tree.Node, *tree.Node, *contract.Error) {
	stored, entry, err := refs.LoadRef(ctx.Namespace, ref)
	if err != nil {
		return nil, nil, nil, err
	}
	win := &platform.WindowInfo{ID: stored.HWND, Title: stored.WindowTitle, App: stored.App, PID: stored.PID}
	root, _, observeErr := observeWindow(ctx, win, 0, defaultBudget*2, defaultTimeout*2)
	if observeErr != nil {
		return nil, nil, nil, observeErr
	}
	node, resolveErr := refs.Resolve(ref, entry, root)
	if resolveErr != nil {
		ctx.Adapter.Release(root)
		return nil, nil, nil, resolveErr
	}
	if stored.WindowTitle != "" {
		win.Title = stored.WindowTitle
	}
	return win, root, node, nil
}

func windowData(win *platform.WindowInfo) map[string]any {
	return map[string]any{
		"app":     win.App,
		"pid":     win.PID,
		"hwnd":    win.ID,
		"window":  win.Title,
		"bounds":  win.Bounds,
		"focused": win.Focused,
	}
}

func describeNode(n *tree.Node) map[string]any {
	out := map[string]any{
		"role": n.Role,
		"ref":  n.Ref,
	}
	if n.Name != "" {
		out["name"] = n.Name
	}
	if n.NativeID != "" {
		out["native_id"] = n.NativeID
	}
	if n.Value != "" {
		out["value"] = n.Value
	}
	if n.Bounds != nil {
		out["bounds"] = n.Bounds
	}
	return out
}

func refCount(root *tree.Node) int {
	count := 0
	tree.Walk(root, func(n *tree.Node) bool {
		if n.Ref != "" {
			count++
		}
		return true
	})
	return count
}

func mustArgs(message string) *contract.Error {
	return contract.NewError(contract.CodeInvalidArgs, message, nil)
}

func invalidRef(ref string) *contract.Error {
	return contract.NewError(contract.CodeInvalidArgs,
		fmt.Sprintf("ref %q must be snapshot-qualified, for example @s8f3k2p9:e1", ref), map[string]any{"ref": ref})
}
