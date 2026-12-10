package cli

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/neko233-com/acdesktop/internal/args"
	"github.com/neko233-com/acdesktop/internal/commands"
	"github.com/neko233-com/acdesktop/internal/contract"
	"github.com/neko233-com/acdesktop/internal/platform/current"
	"github.com/neko233-com/acdesktop/internal/state"
)

type handler func(*commands.Context, *args.Flags) contract.Envelope

var handlers = map[string]handler{
	"status":        commands.Status,
	"apps":          commands.Apps,
	"windows":       commands.Windows,
	"snapshot":      commands.Snapshot,
	"find":          commands.Find,
	"get":           commands.Get,
	"click":         commands.Click,
	"toggle":        commands.Toggle,
	"select":        commands.Select,
	"focus":         commands.Focus,
	"scroll":        commands.ScrollIntoView,
	"set-value":     commands.SetValue,
	"type":          commands.Type,
	"clipboard":     commands.ClipboardCommand,
	"wait":          commands.WaitCommand,
	"screenshot":    commands.ScreenshotCommand,
	"launch":        commands.LaunchApp,
	"close-app":     commands.CloseApp,
	"focus-window":  commands.FocusWindow,
	"move-window":   commands.MoveWindow,
	"resize-window": commands.ResizeWindow,
	"minimize":      commands.MinimizeWindow,
	"maximize":      commands.MaximizeWindow,
	"restore":       commands.RestoreWindow,
	"close-window":  commands.CloseWindow,
	"session":       commands.SessionCommand,
	"skills":        commands.SkillsCommand,
}

// batchHandled marks the one command that dispatches through this table itself,
// so it cannot live in the table without an initialisation cycle.
func batchHandled(name string) (handler, bool) {
	if name == "batch" {
		return BatchCommand, true
	}
	return nil, false
}

const usage = `acdesktop %s - control desktop apps through the OS accessibility tree.

usage: acdesktop <command> [flags] [ref]
       acdesktop gui            open the accessibility tree browser

observation
  status                     platform, permissions and supported surfaces
  apps                       running applications with windows
  windows                    every visible top-level window
  snapshot                   one read of a window's accessibility tree, with refs
  find                       elements matching --role / --name / --containing
  get <ref>                  live field values for one element

interaction
  click <ref>                semantic click; --headed for physical input
  toggle <ref>               toggle a checkbox or switch
  select <ref>               select a list item, tab or radio button
  set-value <ref> --text T   write a value through the value pattern
  type <ref> --text T        set-value first, physical typing with --headed
  focus <ref>                move keyboard focus
  scroll <ref>               scroll an element into view
  wait                       block until a window or element appears; --gone inverts
  screenshot                 write one PNG of a window to --out

clipboard
  clipboard get              read the text clipboard
  clipboard set --text T     replace the text clipboard

apps and windows
  launch <program> [--args "a b"] [--wait]   start a program, optionally until its window exists
  close-app --app X          ask every window of an app to close
  focus-window               bring a window to the foreground
  move-window --x N --y N    move a window without resizing it
  resize-window --width N --height N
  minimize | maximize | restore
  close-window               send WM_CLOSE to one window

system
  batch --file F             run a JSON array of commands in one process
  session start|end|list|status
  skills get <desktop|platform|ffi> [reference]

global flags
  --session ID   isolate snapshots in a session namespace
  --headed       permit synthesized physical input
  --compact      omit bounds from snapshot output
`

// Run executes one CLI invocation and returns the process exit code.
func Run(argv []string, stdout io.Writer) int {
	global, tokens, err := splitGlobals(argv)
	if err != nil {
		return emit(stdout, contract.Failure("", contract.NewError(contract.CodeInvalidArgs, err.Error(), nil)))
	}
	if global.help || len(tokens) == 0 {
		fmt.Fprintf(stdout, usage, commands.Version)
		if len(tokens) == 0 {
			return contract.ExitArgs
		}
		return contract.ExitOK
	}
	command := tokens[0]
	if command == "version" || command == "--version" {
		envelope := contract.Success("version", map[string]any{"version": commands.Version, "contract_version": contract.Version})
		return emit(stdout, envelope)
	}
	run, ok := handlers[command]
	if !ok {
		run, ok = batchHandled(command)
	}
	if !ok {
		envelope := contract.Failure(command, contract.NewError(contract.CodeInvalidArgs,
			fmt.Sprintf("unknown command %q", command), map[string]any{"commands": commandNames()}))
		return emit(stdout, envelope)
	}
	flags, parseErr := args.Parse(tokens[1:])
	if parseErr != nil {
		return emit(stdout, contract.Failure(command, contract.NewError(contract.CodeInvalidArgs, parseErr.Error(), nil)))
	}
	if flags.Bool("help") {
		fmt.Fprintf(stdout, usage, commands.Version)
		return contract.ExitOK
	}
	adapter, adapterErr := current.New()
	if adapterErr != nil {
		return emit(stdout, contract.Failure(command, contract.NewError(contract.CodeInternal, adapterErr.Error(), nil)))
	}
	defer adapter.Close()

	ctx := &commands.Context{
		Adapter:   adapter,
		Namespace: state.Namespace(flags.Str("session")),
		Headed:    flags.Bool("headed") || global.headed,
		Stdin:     os.Stdin,
	}
	return emit(stdout, run(ctx, flags))
}

type globals struct {
	headed  bool
	help    bool
	session string
}

func splitGlobals(argv []string) (globals, []string, error) {
	var g globals
	rest := make([]string, 0, len(argv))
	for i := 0; i < len(argv); i++ {
		token := argv[i]
		switch {
		case token == "--headed":
			g.headed = true
		case token == "--help" || token == "-h":
			g.help = true
		case token == "--session":
			if i+1 >= len(argv) {
				return g, nil, fmt.Errorf("--session needs a value")
			}
			i++
			g.session = argv[i]
			rest = append(rest, "--session", argv[i])
		case strings.HasPrefix(token, "--session="):
			g.session = strings.TrimPrefix(token, "--session=")
			rest = append(rest, token)
		case token == "--desc" || strings.HasPrefix(token, "--desc="):
			if token == "--desc" {
				i++
			}
		default:
			rest = append(rest, token)
		}
	}
	return g, rest, nil
}

func emit(stdout io.Writer, envelope contract.Envelope) int {
	code := envelope.Emit(stdout)
	if envelope.IsArgsFailure() {
		return contract.ExitArgs
	}
	return code
}

func commandNames() []string {
	names := make([]string, 0, len(handlers)+1)
	for name := range handlers {
		names = append(names, name)
	}
	names = append(names, "batch")
	return names
}
