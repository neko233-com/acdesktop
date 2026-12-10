package platform

import (
	"time"

	"github.com/neko233-com/acdesktop/internal/contract"
	"github.com/neko233-com/acdesktop/internal/tree"
)

type App struct {
	Name       string `json:"name"`
	PID        int    `json:"pid"`
	Windows    int    `json:"windows"`
	Executable string `json:"executable,omitempty"`
}

type WindowInfo struct {
	ID      uint64      `json:"id"`
	Title   string      `json:"title"`
	App     string      `json:"app"`
	PID     int         `json:"pid"`
	Bounds  tree.Bounds `json:"bounds"`
	Focused bool        `json:"focused,omitempty"`
	Visible bool        `json:"visible,omitempty"`
}

type ObserveOptions struct {
	MaxDepth int
	Budget   int
	Deadline time.Time
}

type ActionKind string

const (
	ActionClick     ActionKind = "click"
	ActionToggle    ActionKind = "toggle"
	ActionSelect    ActionKind = "select"
	ActionSetValue  ActionKind = "set-value"
	ActionFocus     ActionKind = "focus"
	ActionExpand    ActionKind = "expand"
	ActionCollapse  ActionKind = "collapse"
	ActionScroll    ActionKind = "scroll"
	ActionKeyStroke ActionKind = "keystroke"
)

type Action struct {
	Kind ActionKind
	Text string
	// Headed permits synthesized physical input when no semantic path exists.
	Headed bool
}

type Adapter interface {
	// Name is the platform identifier printed in status output.
	Name() string
	Status() map[string]any
	Apps() ([]App, error)
	Windows() ([]WindowInfo, error)
	// ResolveWindow picks the single window an app, pid or hwnd argument names.
	ResolveWindow(app string, pid int, hwnd uint64) (*WindowInfo, *contract.Error)
	// Observe returns one complete read of the window's accessibility tree and
	// whether that read was whole within the budget.
	Observe(hwnd uint64, opts ObserveOptions) (*tree.Node, bool, error)
	// Act lands the action on a node from Observe.
	Act(n *tree.Node, act Action) (contract.Disposition, *contract.Error)
	// Read returns live field values for a node from Observe.
	Read(n *tree.Node, fields []string) (map[string]any, *contract.Error)
	// Release frees the platform objects one observation holds.
	Release(root *tree.Node)
	// Close releases platform resources held by the process.
	Close()
}

func NotSupported(what string) *contract.Error {
	err := contract.NewError(contract.CodePlatformNotSupport, what+" is not supported on this platform", nil)
	err.Details = map[string]any{"retryable": false}
	return err
}
