package tree

import (
	"strings"
	"unsafe"
)

type Bounds struct {
	X      int `json:"x"`
	Y      int `json:"y"`
	Width  int `json:"width"`
	Height int `json:"height"`
}

// Node is one addressable surface in a window's accessibility tree. Handle is
// the platform's own object for the node; it never leaves the process and is
// never serialized.
type Node struct {
	Role     string  `json:"role"`
	Name     string  `json:"name,omitempty"`
	NativeID string  `json:"native_id,omitempty"`
	Value    string  `json:"value,omitempty"`
	Enabled  *bool   `json:"enabled,omitempty"`
	Bounds   *Bounds `json:"bounds,omitempty"`
	Ref      string  `json:"ref,omitempty"`

	Children         []*Node `json:"children,omitempty"`
	ChildrenCount    int     `json:"children_count,omitempty"`
	SubtreeTruncated bool    `json:"subtree_truncated,omitempty"`

	// Handle is the platform's own object for this node. It never leaves the
	// process, is never serialized, and is only valid until its observation is
	// released.
	Handle unsafe.Pointer `json:"-"`
	Depth  int            `json:"-"`
}

func (n *Node) Addressable() bool { return Interactive[n.Role] }

// Walk visits n and every descendant in depth-first order. Returning false
// stops the descent into that node.
func Walk(n *Node, fn func(*Node) bool) {
	if n == nil || !fn(n) {
		return
	}
	for _, child := range n.Children {
		Walk(child, fn)
	}
}

func (n *Node) Find(pred func(*Node) bool) *Node {
	var found *Node
	Walk(n, func(cur *Node) bool {
		if cur != n && pred(cur) {
			found = cur
			return false
		}
		return true
	})
	return found
}

func Label(n *Node) string {
	if n.Name != "" {
		return n.Name
	}
	if n.NativeID != "" {
		return n.NativeID
	}
	return "(unnamed " + n.Role + ")"
}

func NormalizeRole(raw string) string {
	return strings.ToLower(strings.TrimSpace(raw))
}

// Interactive is the role set that receives refs: an element gets one when the
// user can act on it directly.
var Interactive = map[string]bool{
	"button":       true,
	"checkbox":     true,
	"combobox":     true,
	"edit":         true,
	"hyperlink":    true,
	"listitem":     true,
	"menuitem":     true,
	"radio":        true,
	"radiobutton":  true,
	"slider":       true,
	"splitbutton":  true,
	"tabitem":      true,
	"treeitem":     true,
	"dataitem":     true,
	"thumb":        true,
	"spinner":      true,
	"calendar":     true,
	"menu":         false,
	"tree":         false,
	"list":         false,
	"table":        false,
	"document":     false,
	"pane":         false,
	"group":        false,
	"window":       false,
	"custom":       false,
	"text":         false,
	"image":        false,
	"titlebar":     false,
	"toolbar":      false,
	"statusbar":    false,
	"scrollbar":    false,
	"header":       false,
	"headeritem":   false,
	"separator":    false,
	"tooltip":      false,
	"progressbar":  false,
	"appbar":       false,
	"datagrid":     false,
	"semanticzoom": false,
}

func Count(n *Node) int {
	total := 0
	Walk(n, func(*Node) bool { total++; return true })
	return total
}
