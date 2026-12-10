package commands

import (
	"time"

	"github.com/neko233-com/acdesktop/internal/contract"
	"github.com/neko233-com/acdesktop/internal/platform"
	"github.com/neko233-com/acdesktop/internal/refs"
	"github.com/neko233-com/acdesktop/internal/tree"
)

// Capture reads one window, assigns refs depth-first and stores the refmap, so
// both the CLI and the tree browser hand out refs that resolve later.
func Capture(adapter platform.Adapter, namespace string, win *platform.WindowInfo, depth, budget int, timeout time.Duration) (*tree.Node, string, bool, *contract.Error) {
	root, complete, err := adapter.Observe(win.ID, platform.ObserveOptions{
		MaxDepth: depth,
		Budget:   budget,
		Deadline: time.Now().Add(timeout),
	})
	if err != nil {
		mapped := contract.NewError(contract.CodeInternal, "reading the accessibility tree failed: "+err.Error(),
			map[string]any{"hwnd": win.ID, "retryable": true})
		mapped.PlatformDetail = err.Error()
		return nil, "", false, mapped
	}
	sid := refs.SnapshotID()
	entries, _ := assignRefs(root, sid, identityCounts(root), 0)
	stored := &refs.Map{
		SnapshotID:  sid,
		Namespace:   namespace,
		Platform:    adapter.Name(),
		PID:         win.PID,
		HWND:        win.ID,
		App:         win.App,
		WindowTitle: win.Title,
		Complete:    complete,
		Entries:     entries,
	}
	if saveErr := refs.Save(namespace, stored); saveErr != nil {
		adapter.Release(root)
		return nil, "", false, contract.NewError(contract.CodeInternal, "saving the snapshot refmap failed: "+saveErr.Error(), nil)
	}
	return root, sid, complete, nil
}
