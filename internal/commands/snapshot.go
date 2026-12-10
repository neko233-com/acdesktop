package commands

import (
	"strconv"

	"github.com/neko233-com/acdesktop/internal/args"
	"github.com/neko233-com/acdesktop/internal/contract"
	"github.com/neko233-com/acdesktop/internal/platform"
	"github.com/neko233-com/acdesktop/internal/refs"
	"github.com/neko233-com/acdesktop/internal/tree"
)

type presentOptions struct {
	interactiveOnly bool
	skeleton        bool
	compact         bool
	maxDepth        int
}

func Snapshot(ctx *Context, f *args.Flags) contract.Envelope {
	if drill := f.Str("root"); drill != "" {
		return drillDown(ctx, f, drill)
	}
	win, winErr := targetWindow(ctx, f)
	if winErr != nil {
		return contract.Failure("snapshot", winErr)
	}
	depth := f.Int("depth", 0)
	root, sid, complete, captureErr := Capture(ctx.Adapter, ctx.Namespace, win, depth, defaultBudget, ctx.timeout(f.Int("timeout-ms", 0)))
	if captureErr != nil {
		return contract.Failure("snapshot", captureErr)
	}
	defer ctx.Adapter.Release(root)

	presented := present(root, presentOptions{
		interactiveOnly: f.Bool("interactive"),
		skeleton:        f.Bool("skeleton"),
		compact:         f.Bool("compact"),
		maxDepth:        depth,
	})
	return contract.Success("snapshot", snapshotData(win, sid, presented, root, complete))
}

func drillDown(ctx *Context, f *args.Flags, drill string) contract.Envelope {
	stored, entry, loadErr := refs.LoadRef(ctx.Namespace, drill)
	if loadErr != nil {
		return contract.Failure("snapshot", loadErr)
	}
	win := &platform.WindowInfo{ID: stored.HWND, Title: stored.WindowTitle, App: stored.App, PID: stored.PID}
	root, complete, observeErr := observeWindow(ctx, win, 0, defaultBudget*2, ctx.timeout(f.Int("timeout-ms", 0)))
	if observeErr != nil {
		return contract.Failure("snapshot", observeErr)
	}
	defer ctx.Adapter.Release(root)

	target, resolveErr := refs.Resolve(drill, entry, root)
	if resolveErr != nil {
		return contract.Failure("snapshot", resolveErr)
	}
	counts := identityCounts(root)
	start := highestOrdinal(stored.Entries)
	fresh, _ := assignRefs(target, stored.SnapshotID, counts, start)
	stored.Entries = mergeEntries(stored.Entries, fresh, target)
	stored.Complete = complete
	if err := refs.Save(ctx.Namespace, stored); err != nil {
		mapped := contract.NewError(contract.CodeInternal, "saving the drilled snapshot failed: "+err.Error(), nil)
		return contract.Failure("snapshot", mapped)
	}
	presented := present(target, presentOptions{
		interactiveOnly: f.Bool("interactive"),
		skeleton:        false,
		compact:         f.Bool("compact"),
		maxDepth:        f.Int("depth", 0),
	})
	return contract.Success("snapshot", snapshotData(win, stored.SnapshotID, presented, root, complete))
}

func snapshotData(win *platform.WindowInfo, sid string, presented, root *tree.Node, complete bool) map[string]any {
	data := map[string]any{
		"app":         win.App,
		"pid":         win.PID,
		"hwnd":        win.ID,
		"window":      win.Title,
		"bounds":      win.Bounds,
		"snapshot_id": sid,
		"ref_count":   refCount(presented),
		"complete":    complete,
		"tree":        presented,
	}
	if !complete {
		data["truncated"] = true
		data["nodes_observed"] = tree.Count(root)
		data["identity_unproven"] = true
	}
	return data
}

func targetWindow(ctx *Context, f *args.Flags) (*platform.WindowInfo, *contract.Error) {
	app := f.Str("app")
	pid := f.Int("pid", 0)
	var hwnd uint64
	if raw := f.Str("hwnd"); raw != "" {
		parsed, err := strconv.ParseUint(raw, 0, 64)
		if err != nil {
			return nil, contract.NewError(contract.CodeInvalidArgs, "--hwnd must be a decimal or 0x window handle", map[string]any{"hwnd": raw})
		}
		hwnd = parsed
	}
	if app == "" && pid == 0 && hwnd == 0 {
		return nil, mustArgs("name a target window with --app, --pid or --hwnd")
	}
	win, err := ctx.Adapter.ResolveWindow(app, pid, hwnd)
	if err != nil {
		return nil, err
	}
	return win, nil
}

func identityKeys(root *tree.Node) map[string]int {
	counts := map[string]int{}
	tree.Walk(root, func(n *tree.Node) bool {
		counts[identityKey(n.Role, n.NativeID, n.Name)]++
		return true
	})
	return counts
}

func identityCounts(root *tree.Node) map[string]int { return identityKeys(root) }

func identityKey(role, nativeID, name string) string {
	return role + "\x00" + nativeID + "\x00" + name
}

func assignRefs(root *tree.Node, sid string, counts map[string]int, start int) ([]refs.Entry, int) {
	entries := make([]refs.Entry, 0, 64)
	ordinal := start
	tree.Walk(root, func(n *tree.Node) bool {
		if !n.Addressable() {
			return true
		}
		ordinal++
		n.Ref = refs.Qualify(sid, ordinal)
		entries = append(entries, refs.Entry{
			Ref:      n.Ref,
			Role:     n.Role,
			NativeID: n.NativeID,
			Name:     n.Name,
			Unique:   counts[identityKey(n.Role, n.NativeID, n.Name)] == 1,
		})
		return true
	})
	return entries, ordinal
}

func highestOrdinal(entries []refs.Entry) int {
	highest := 0
	for _, entry := range entries {
		if _, ordinal, ok := refs.SplitRef(entry.Ref); ok && ordinal > highest {
			highest = ordinal
		}
	}
	return highest
}

func mergeEntries(previous, fresh []refs.Entry, drilled *tree.Node) []refs.Entry {
	replaced := map[string]bool{}
	tree.Walk(drilled, func(n *tree.Node) bool {
		replaced[identityKey(n.Role, n.NativeID, n.Name)] = true
		return true
	})
	merged := make([]refs.Entry, 0, len(previous)+len(fresh))
	for _, entry := range previous {
		if replaced[identityKey(entry.Role, entry.NativeID, entry.Name)] {
			continue
		}
		merged = append(merged, entry)
	}
	return append(merged, fresh...)
}

// present copies the tree for output, keeping refs and the requested level of
// detail while dropping platform handles.
func present(n *tree.Node, opts presentOptions) *tree.Node {
	built, _ := presentNode(n, opts, 0)
	return built
}

func presentNode(n *tree.Node, opts presentOptions, depth int) (*tree.Node, bool) {
	if opts.maxDepth > 0 && depth > opts.maxDepth {
		return nil, false
	}
	out := &tree.Node{
		Role:     n.Role,
		Name:     n.Name,
		NativeID: n.NativeID,
		Value:    n.Value,
		Ref:      n.Ref,
	}
	if !opts.compact {
		out.Bounds = n.Bounds
		out.Enabled = n.Enabled
	}
	if opts.skeleton && depth >= 1 && len(n.Children) > 0 {
		out.Children = nil
		out.ChildrenCount = len(n.Children)
		out.SubtreeTruncated = true
		return out, true
	}
	for _, child := range n.Children {
		if opts.maxDepth > 0 && depth+1 > opts.maxDepth {
			out.ChildrenCount = len(n.Children)
			out.SubtreeTruncated = true
			break
		}
		built, kept := presentNode(child, opts, depth+1)
		if kept {
			out.Children = append(out.Children, built)
		}
	}
	if opts.interactiveOnly && depth > 0 && !n.Addressable() && len(out.Children) == 0 {
		return nil, false
	}
	return out, true
}
