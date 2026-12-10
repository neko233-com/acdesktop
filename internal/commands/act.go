package commands

import (
	"github.com/neko233-com/acdesktop/internal/args"
	"github.com/neko233-com/acdesktop/internal/contract"
	"github.com/neko233-com/acdesktop/internal/platform"
	"github.com/neko233-com/acdesktop/internal/tree"
)

func Click(ctx *Context, f *args.Flags) contract.Envelope {
	return runAction(ctx, "click", platform.ActionClick, f)
}

func Toggle(ctx *Context, f *args.Flags) contract.Envelope {
	return runAction(ctx, "toggle", platform.ActionToggle, f)
}

func Select(ctx *Context, f *args.Flags) contract.Envelope {
	return runAction(ctx, "select", platform.ActionSelect, f)
}

func Focus(ctx *Context, f *args.Flags) contract.Envelope {
	return runAction(ctx, "focus", platform.ActionFocus, f)
}

func ScrollIntoView(ctx *Context, f *args.Flags) contract.Envelope {
	return runAction(ctx, "scroll", platform.ActionScroll, f)
}

func SetValue(ctx *Context, f *args.Flags) contract.Envelope {
	return runAction(ctx, "set-value", platform.ActionSetValue, f)
}

func Type(ctx *Context, f *args.Flags) contract.Envelope {
	ref := refArg(f)
	if ref == "" {
		return contract.Failure("type", mustArgs("type needs a snapshot-qualified ref"))
	}
	text := f.Str("text")
	if text == "" && len(f.Pos) > 1 {
		text = f.Pos[1]
	}
	if text == "" {
		return contract.Failure("type", mustArgs("type needs --text"))
	}
	_, root, node, resolveErr := resolveTarget(ctx, ref)
	if resolveErr != nil {
		return contract.Failure("type", resolveErr)
	}
	defer ctx.Adapter.Release(root)

	disposition, actErr := ctx.Adapter.Act(node, platform.Action{Kind: platform.ActionSetValue, Text: text})
	if actErr != nil && actErr.Code == contract.CodeActionNotSupported && (ctx.Headed || f.Bool("headed")) {
		disposition, actErr = ctx.Adapter.Act(node, platform.Action{Kind: platform.ActionKeyStroke, Text: text, Headed: true})
	}
	if actErr != nil {
		return contract.Failure("type", actErr)
	}
	return contract.Success("type", actionData("type", ref, node, disposition))
}

func runAction(ctx *Context, command string, kind platform.ActionKind, f *args.Flags) contract.Envelope {
	ref := refArg(f)
	if ref == "" {
		return contract.Failure(command, mustArgs(command+" needs a snapshot-qualified ref"))
	}
	text := f.Str("text")
	if kind == platform.ActionSetValue && text == "" {
		return contract.Failure(command, mustArgs("set-value needs --text"))
	}
	headed := ctx.Headed || f.Bool("headed")
	_, root, node, resolveErr := resolveTarget(ctx, ref)
	if resolveErr != nil {
		return contract.Failure(command, resolveErr)
	}
	defer ctx.Adapter.Release(root)

	disposition, actErr := ctx.Adapter.Act(node, platform.Action{Kind: kind, Text: text, Headed: headed})
	if actErr != nil {
		return contract.Failure(command, actErr)
	}
	return contract.Success(command, actionData(command, ref, node, disposition))
}

func actionData(command, ref string, node *tree.Node, disposition contract.Disposition) map[string]any {
	data := map[string]any{
		"action":      command,
		"ref":         ref,
		"role":        node.Role,
		"disposition": disposition,
	}
	if node.Name != "" {
		data["name"] = node.Name
	}
	if node.Bounds != nil {
		data["bounds"] = node.Bounds
	}
	return data
}

func refArg(f *args.Flags) string {
	if ref := f.Str("ref"); ref != "" {
		return ref
	}
	if len(f.Pos) > 0 {
		return f.Pos[0]
	}
	return ""
}
