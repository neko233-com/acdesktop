package commands

import (
	"github.com/neko233-com/acdesktop/internal/args"
	"github.com/neko233-com/acdesktop/internal/contract"
	"github.com/neko233-com/acdesktop/internal/platform"
)

// ClipboardCommand reads or writes the text clipboard. Reading an empty
// clipboard is a successful read of nothing, not an error.
func ClipboardCommand(ctx *Context, f *args.Flags) contract.Envelope {
	action := "get"
	if len(f.Pos) > 0 {
		action = f.Pos[0]
	}
	board, boardErr := platform.ClipboardOf(ctx.Adapter)
	if boardErr != nil {
		return contract.Failure("clipboard", boardErr)
	}
	switch action {
	case "get":
		text, err := board.ReadClipboard()
		if err != nil {
			return contract.Failure("clipboard", err)
		}
		return contract.Success("clipboard", map[string]any{"action": "get", "text": text, "length": len([]rune(text))})
	case "set":
		text := f.Str("text")
		if !f.Has("text") && len(f.Pos) > 1 {
			text = f.Pos[1]
		}
		if !f.Has("text") && len(f.Pos) <= 1 {
			return contract.Failure("clipboard", mustArgs("clipboard set needs --text"))
		}
		if err := board.WriteClipboard(text); err != nil {
			return contract.Failure("clipboard", err)
		}
		return contract.Success("clipboard", map[string]any{"action": "set", "length": len([]rune(text))})
	}
	return contract.Failure("clipboard", mustArgs("clipboard action must be get or set"))
}
