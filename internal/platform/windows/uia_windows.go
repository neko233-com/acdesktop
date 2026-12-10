//go:build windows

package windows

import (
	"errors"
	"sync"
	"time"
	"unsafe"

	"github.com/neko233-com/acdesktop/internal/platform"
	"github.com/neko233-com/acdesktop/internal/tree"
)

const (
	uiaGetRootElement    = 5
	uiaElementFromHandle = 6
	uiaGetFocusedElement = 8
	uiaGetRawViewWalker  = 14
)

const (
	elemSetFocus                    = 3
	elemGetCurrentPattern           = 16
	elemGetCurrentProcessID         = 20
	elemGetCurrentControlType       = 21
	elemGetCurrentName              = 23
	elemGetCurrentHasKeyboardFocus  = 26
	elemGetCurrentIsEnabled         = 28
	elemGetCurrentAutomationID      = 29
	elemGetCurrentClassName         = 30
	elemGetCurrentHelpText          = 31
	elemGetCurrentIsOffscreen       = 38
	elemGetCurrentBoundingRectangle = 43
)

const (
	walkerGetFirstChild  = 4
	walkerGetNextSibling = 6
)

const (
	patternInvoke         = 10000
	patternValue          = 10002
	patternExpandCollapse = 10005
	patternSelectionItem  = 10010
	patternToggle         = 10015
	patternScrollItem     = 10017
)

var (
	automationOnce sync.Once
	automationPtr  comPtr
	automationErr  error
	// automationMu serializes every call because the UIA client object is not
	// goroutine safe even in the multithreaded apartment.
	automationMu sync.Mutex
)

func automation() (comPtr, error) {
	automationOnce.Do(func() {
		if err := coInitialize(); err != nil {
			automationErr = err
			return
		}
		automationPtr, automationErr = coCreateAutomation()
	})
	return automationPtr, automationErr
}

func rawWalker(automation comPtr) (comPtr, error) {
	var out unsafe.Pointer
	if _, err := comCall(automation, uiaGetRawViewWalker, uintptr(unsafe.Pointer(&out))); err != nil {
		return nil, err
	}
	return out, nil
}

func elementFromHandle(automation comPtr, hwnd uintptr) (comPtr, error) {
	var out unsafe.Pointer
	if _, err := comCall(automation, uiaElementFromHandle, hwnd, uintptr(unsafe.Pointer(&out))); err != nil {
		return nil, err
	}
	return out, nil
}

func walkerFirstChild(walker, elem comPtr) comPtr {
	var out unsafe.Pointer
	if _, err := comCall(walker, walkerGetFirstChild, uintptr(elem), uintptr(unsafe.Pointer(&out))); err != nil {
		return nil
	}
	return out
}

func walkerNextSibling(walker, elem comPtr) comPtr {
	var out unsafe.Pointer
	if _, err := comCall(walker, walkerGetNextSibling, uintptr(elem), uintptr(unsafe.Pointer(&out))); err != nil {
		return nil
	}
	return out
}

func elemString(elem comPtr, slot int) string {
	var p *uint16
	if _, err := comCall(elem, slot, uintptr(unsafe.Pointer(&p))); err != nil {
		return ""
	}
	return bstrString(p)
}

func elemInt32(elem comPtr, slot int) int32 {
	var v int32
	if _, err := comCall(elem, slot, uintptr(unsafe.Pointer(&v))); err != nil {
		return 0
	}
	return v
}

func elemBool(elem comPtr, slot int) bool {
	var v int32
	if _, err := comCall(elem, slot, uintptr(unsafe.Pointer(&v))); err != nil {
		return false
	}
	return v != 0
}

type rect struct {
	Left   int32
	Top    int32
	Right  int32
	Bottom int32
}

func elemBounds(elem comPtr) *tree.Bounds {
	var r rect
	if _, err := comCall(elem, elemGetCurrentBoundingRectangle, uintptr(unsafe.Pointer(&r))); err != nil {
		return nil
	}
	return &tree.Bounds{X: int(r.Left), Y: int(r.Top), Width: int(r.Right - r.Left), Height: int(r.Bottom - r.Top)}
}

func elemPattern(elem comPtr, pattern int) comPtr {
	var out unsafe.Pointer
	if _, err := comCall(elem, elemGetCurrentPattern, uintptr(uint32(pattern)), uintptr(unsafe.Pointer(&out))); err != nil {
		return nil
	}
	return out
}

func elemValue(elem comPtr) string {
	pattern := elemPattern(elem, patternValue)
	if pattern == nil {
		return ""
	}
	defer comRelease(pattern)
	var p *uint16
	if _, err := comCall(pattern, 4, uintptr(unsafe.Pointer(&p))); err != nil {
		return ""
	}
	return bstrString(p)
}

func setPatternValue(pattern comPtr, text string) error {
	value, err := bstrAlloc(text)
	if err != nil {
		return err
	}
	defer bstrFree(value)
	_, err = comCall(pattern, 3, value)
	return err
}

func observe(hwnd uintptr, opts platform.ObserveOptions) (*tree.Node, bool, error) {
	automationMu.Lock()
	defer automationMu.Unlock()

	automation, err := automation()
	if err != nil {
		return nil, false, err
	}
	walker, err := rawWalker(automation)
	if err != nil {
		return nil, false, err
	}
	defer comRelease(walker)

	window, err := elementFromHandle(automation, hwnd)
	if err != nil {
		return nil, false, err
	}
	remaining := opts.Budget
	complete := true
	root := buildNode(walker, window, 0, opts, &remaining, &complete)
	if root == nil {
		comRelease(window)
		return nil, false, errNoWindowTree
	}
	return root, complete, nil
}

var errNoWindowTree = errors.New("UI Automation returned no element tree for the window")

func buildNode(walker, elem comPtr, depth int, opts platform.ObserveOptions, remaining *int, complete *bool) *tree.Node {
	if elem == nil {
		return nil
	}
	if *remaining <= 0 || (!opts.Deadline.IsZero() && time.Now().After(opts.Deadline)) {
		*complete = false
		return nil
	}
	*remaining--

	node := &tree.Node{
		Role:     roleName(elemInt32(elem, elemGetCurrentControlType)),
		Name:     elemString(elem, elemGetCurrentName),
		NativeID: elemString(elem, elemGetCurrentAutomationID),
		Bounds:   elemBounds(elem),
		Handle:   elem,
		Depth:    depth,
	}
	if !elemBool(elem, elemGetCurrentIsEnabled) {
		disabled := false
		node.Enabled = &disabled
	}
	if node.Role == "edit" || node.Role == "document" {
		node.Value = elemValue(elem)
	}

	if opts.MaxDepth > 0 && depth >= opts.MaxDepth {
		if walkerFirstChild(walker, elem) != nil {
			node.SubtreeTruncated = true
			*complete = false
		}
		return node
	}

	child := walkerFirstChild(walker, elem)
	for child != nil {
		built := buildNode(walker, child, depth+1, opts, remaining, complete)
		if built != nil {
			node.Children = append(node.Children, built)
		}
		if *remaining <= 0 {
			node.SubtreeTruncated = true
			return node
		}
		child = walkerNextSibling(walker, child)
	}
	return node
}

// releaseTree frees the COM references an observation holds. Nodes are only
// valid until this runs.
func releaseTree(n *tree.Node) {
	if n == nil {
		return
	}
	tree.Walk(n, func(cur *tree.Node) bool {
		if cur.Handle != nil {
			comRelease(cur.Handle)
			cur.Handle = nil
		}
		return true
	})
}
