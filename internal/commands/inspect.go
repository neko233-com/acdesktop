package commands

import (
	"strings"

	"github.com/neko233-com/acdesktop/internal/args"
	"github.com/neko233-com/acdesktop/internal/contract"
	"github.com/neko233-com/acdesktop/internal/platform"
	"github.com/neko233-com/acdesktop/internal/refs"
	"github.com/neko233-com/acdesktop/internal/state"
	"github.com/neko233-com/acdesktop/internal/tree"
)

func Status(ctx *Context, _ *args.Flags) contract.Envelope {
	root, _ := state.Root()
	data := ctx.Adapter.Status()
	data["state_root"] = root
	data["session_namespace"] = ctx.Namespace
	data["contract_version"] = contract.Version
	data["version"] = Version
	return contract.Success("status", data)
}

func Apps(ctx *Context, _ *args.Flags) contract.Envelope {
	apps, err := ctx.Adapter.Apps()
	if err != nil {
		return contract.Failure("apps", contract.NewError(contract.CodeInternal, err.Error(), nil))
	}
	return contract.Success("apps", map[string]any{"apps": apps, "count": len(apps)})
}

func Windows(ctx *Context, _ *args.Flags) contract.Envelope {
	list, err := ctx.Adapter.Windows()
	if err != nil {
		return contract.Failure("windows", contract.NewError(contract.CodeInternal, err.Error(), nil))
	}
	return contract.Success("windows", map[string]any{"windows": list, "count": len(list)})
}

func Find(ctx *Context, f *args.Flags) contract.Envelope {
	win, winErr := targetWindow(ctx, f)
	if winErr != nil {
		return contract.Failure("find", winErr)
	}
	root, complete, observeErr := observeWindow(ctx, win, 0, defaultBudget*2, ctx.timeout(f.Int("timeout-ms", 0)))
	if observeErr != nil {
		return contract.Failure("find", observeErr)
	}
	defer ctx.Adapter.Release(root)

	role := strings.ToLower(f.Str("role"))
	exact := f.Str("name")
	containing := f.Str("containing")
	limit := f.Int("limit", 20)
	if limit <= 0 {
		limit = 20
	}

	sid := refs.SnapshotID()
	entries, _ := assignRefs(root, sid, identityCounts(root), 0)

	matches := make([]map[string]any, 0, limit)
	tree.Walk(root, func(n *tree.Node) bool {
		if len(matches) >= limit {
			return false
		}
		if role != "" && n.Role != role {
			return true
		}
		if exact != "" && n.Name != exact {
			return true
		}
		if containing != "" && !strings.Contains(strings.ToLower(n.Name), strings.ToLower(containing)) {
			return true
		}
		if n.Ref == "" {
			return true
		}
		matches = append(matches, describeNode(n))
		return true
	})

	if len(matches) == 0 {
		return contract.Failure("find", contract.NewError(contract.CodeElementNotFound,
			"no element matches the selector in this window",
			map[string]any{"role": role, "name": exact, "containing": containing, "retryable": true}))
	}

	stored := &refs.Map{
		SnapshotID:  sid,
		Namespace:   ctx.Namespace,
		Platform:    ctx.Adapter.Name(),
		PID:         win.PID,
		HWND:        win.ID,
		App:         win.App,
		WindowTitle: win.Title,
		Complete:    complete,
		Entries:     entries,
	}
	if err := refs.Save(ctx.Namespace, stored); err != nil {
		return contract.Failure("find", contract.NewError(contract.CodeInternal, "saving the refmap failed: "+err.Error(), nil))
	}
	return contract.Success("find", map[string]any{
		"app":         win.App,
		"window":      win.Title,
		"snapshot_id": sid,
		"complete":    complete,
		"count":       len(matches),
		"matches":     matches,
	})
}

func Get(ctx *Context, f *args.Flags) contract.Envelope {
	ref := f.Str("ref")
	if ref == "" && len(f.Pos) > 0 {
		ref = f.Pos[0]
	}
	if ref == "" {
		return contract.Failure("get", mustArgs("get needs a snapshot-qualified ref"))
	}
	_, root, node, resolveErr := resolveTarget(ctx, ref)
	if resolveErr != nil {
		return contract.Failure("get", resolveErr)
	}
	defer ctx.Adapter.Release(root)

	fields := fieldList(f)
	values, readErr := ctx.Adapter.Read(node, fields)
	if readErr != nil {
		return contract.Failure("get", readErr)
	}
	values["ref"] = ref
	return contract.Success("get", values)
}

func fieldList(f *args.Flags) []string {
	raw := f.Str("field")
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func SessionCommand(ctx *Context, f *args.Flags) contract.Envelope {
	action := "status"
	if len(f.Pos) > 0 {
		action = f.Pos[0]
	}
	switch action {
	case "start":
		id := refs.SnapshotID()
		session, err := state.StartSession(id, f.Str("desc"))
		if err != nil {
			return contract.Failure("session", contract.NewError(contract.CodeInternal, "starting the session failed: "+err.Error(), nil))
		}
		return contract.Success("session", map[string]any{
			"state":             "started",
			"session_id":        session.ID,
			"namespace":         session.ID,
			"started_at":        session.StartedAt,
			"control_indicator": map[string]any{"rendered": false},
		})
	case "end":
		id := ctx.Namespace
		if len(f.Pos) > 1 {
			id = f.Pos[1]
		}
		if id == "default" {
			return contract.Failure("session", mustArgs("session end needs a session id; none is active"))
		}
		if err := state.EndSession(id); err != nil {
			return contract.Failure("session", contract.NewError(contract.CodeInternal, "ending the session failed: "+err.Error(), nil))
		}
		return contract.Success("session", map[string]any{"state": "ended", "session_id": id})
	case "list":
		sessions, err := state.ListSessions()
		if err != nil {
			return contract.Failure("session", contract.NewError(contract.CodeInternal, err.Error(), nil))
		}
		return contract.Success("session", map[string]any{"sessions": sessions, "count": len(sessions)})
	case "status":
		return contract.Success("session", map[string]any{
			"namespace": ctx.Namespace,
			"active":    ctx.Namespace != "default",
		})
	}
	return contract.Failure("session", mustArgs("session action must be start, end, list or status"))
}

func windowlessData(win *platform.WindowInfo) map[string]any { return windowData(win) }
