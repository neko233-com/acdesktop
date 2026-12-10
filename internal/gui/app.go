package gui

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/neko233-com/acdesktop/internal/commands"
	"github.com/neko233-com/acdesktop/internal/contract"
	"github.com/neko233-com/acdesktop/internal/platform"
	"github.com/neko233-com/acdesktop/internal/platform/current"
	"github.com/neko233-com/acdesktop/internal/state"
	"github.com/neko233-com/acdesktop/internal/tree"
)

type rowItem struct {
	node        *tree.Node
	depth       int
	hasChildren bool
	open        bool
}

type model struct {
	adapter        platform.Adapter
	namespace      string
	windows        []platform.WindowInfo
	selectedWindow int
	root           *tree.Node
	snapshotID     string
	expanded       map[*tree.Node]bool
	selected       int
	treeList       *ui.ListState
	rows           []rowItem
	query          string
	mode           int
	status         string
	complete       bool
	observing      bool
	splitX         float32
	splitY         float32
	pendingApp     string
	window         *mygo.Window
}

func Run(argv []string) {
	m := newModel()
	for i := 0; i < len(argv); i++ {
		if argv[i] == "--app" && i+1 < len(argv) {
			m.pendingApp = argv[i+1]
		}
	}
	mygo.App.WhenReady(func() {
		m.window = mygo.NewWindow(mygo.WindowOptions{
			Title:     "acdesktop - 无障碍树浏览器",
			Width:     1240,
			Height:    820,
			MinWidth:  940,
			MinHeight: 560,
			StateKey:  "browser",
			Content:   ui.View(m.view),
		})
		m.reloadWindows()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func newModel() *model {
	adapter, err := current.New()
	if err != nil {
		log.Fatal(err)
	}
	m := &model{
		adapter:        adapter,
		namespace:      state.Namespace(""),
		expanded:       map[*tree.Node]bool{},
		status:         "选择窗口开始读取",
		splitX:         320,
		splitY:         420,
		treeList:       &ui.ListState{RowHeight: 26},
		selectedWindow: -1,
	}
	m.treeList.Selected = &m.selected
	return m
}

func (m *model) reloadWindows() {
	m.status = "枚举窗口…"
	go func() {
		windows, err := m.adapter.Windows()
		m.window.Update(func() {
			if err != nil {
				m.status = "枚举窗口失败: " + err.Error()
				return
			}
			m.windows = windows
			m.status = fmt.Sprintf("%d 个可见窗口", len(windows))
			if m.selectedWindow < 0 {
				m.selectedWindow = 0
				for i, win := range windows {
					if win.Focused {
						m.selectedWindow = i
						break
					}
				}
				if m.pendingApp != "" {
					wanted := strings.ToLower(strings.TrimSuffix(m.pendingApp, ".exe"))
					for i, win := range windows {
						if strings.ToLower(strings.TrimSuffix(win.App, ".exe")) == wanted {
							m.selectedWindow = i
							break
						}
					}
				}
				m.observe()
			}
		})
	}()
}

func (m *model) currentWindow() *platform.WindowInfo {
	if m.selectedWindow < 0 || m.selectedWindow >= len(m.windows) {
		return nil
	}
	return &m.windows[m.selectedWindow]
}

func (m *model) observe() {
	win := m.currentWindow()
	if win == nil || m.observing {
		return
	}
	m.observing = true
	m.status = "读取无障碍树…"
	target := *win
	go func() {
		root, sid, complete, err := commands.Capture(m.adapter, m.namespace, &target, 0, 16000, 12*time.Second)
		m.window.Update(func() {
			m.observing = false
			if err != nil {
				m.status = describeError(err)
				return
			}
			m.swapRoot(root, sid, complete)
		})
	}()
}

func (m *model) swapRoot(root *tree.Node, sid string, complete bool) {
	if m.root != nil {
		m.adapter.Release(m.root)
	}
	m.root = root
	m.snapshotID = sid
	m.complete = complete
	m.selected = 0
	m.expanded = map[*tree.Node]bool{}
	if root != nil {
		expandDepth(m.expanded, root, 2)
	}
	label := "完整"
	if !complete {
		label = "预算内截断"
	}
	m.status = fmt.Sprintf("%d 节点 · %d ref · %s · %s", tree.Count(root), refCount(root), label, sid)
}

func (m *model) perform(kind platform.ActionKind) {
	node := m.selectedNode()
	if node == nil {
		return
	}
	if m.window == nil {
		return
	}
	label := string(kind)
	m.status = "执行 " + label + "…"
	go func() {
		disposition, err := m.adapter.Act(node, platform.Action{Kind: kind})
		m.window.Update(func() {
			if err != nil {
				m.status = "失败 " + describeError(err)
				return
			}
			m.status = label + " · " + disposition.Delivery
		})
	}()
}

func (m *model) selectedNode() *tree.Node {
	if m.selected < 0 || m.selected >= len(m.rows) {
		return nil
	}
	return m.rows[m.selected].node
}

func (m *model) flatten() {
	m.rows = m.rows[:0]
	if m.root == nil {
		return
	}
	query := strings.ToLower(strings.TrimSpace(m.query))
	if query != "" {
		tree.Walk(m.root, func(n *tree.Node) bool {
			if len(m.rows) >= 500 {
				return false
			}
			haystack := strings.ToLower(n.Name + " " + n.NativeID + " " + n.Role)
			if strings.Contains(haystack, query) {
				m.rows = append(m.rows, rowItem{node: n})
			}
			return true
		})
		return
	}
	var walk func(n *tree.Node, depth int)
	walk = func(n *tree.Node, depth int) {
		if m.mode == 1 && depth > 0 && !n.Addressable() && !hasAddressable(n) {
			return
		}
		open := m.expanded[n]
		m.rows = append(m.rows, rowItem{node: n, depth: depth, hasChildren: len(n.Children) > 0, open: open})
		if !open {
			return
		}
		for _, child := range n.Children {
			walk(child, depth+1)
		}
	}
	walk(m.root, 0)
}

func hasAddressable(n *tree.Node) bool {
	found := false
	tree.Walk(n, func(cur *tree.Node) bool {
		if found {
			return false
		}
		if cur.Addressable() {
			found = true
		}
		return true
	})
	return found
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

func expandDepth(open map[*tree.Node]bool, n *tree.Node, depth int) {
	if depth < 0 || len(n.Children) == 0 {
		return
	}
	open[n] = true
	for _, child := range n.Children {
		expandDepth(open, child, depth-1)
	}
}

func (m *model) expandAll() {
	if m.root == nil {
		return
	}
	if tree.Count(m.root) > 1200 {
		m.status = "节点太多，只展开三层"
		expandDepth(m.expanded, m.root, 3)
		return
	}
	tree.Walk(m.root, func(n *tree.Node) bool {
		if len(n.Children) > 0 {
			m.expanded[n] = true
		}
		return true
	})
}

func (m *model) collapseAll() {
	m.expanded = map[*tree.Node]bool{}
	if m.root != nil {
		m.expanded[m.root] = true
	}
}

func describeError(err *contract.Error) string {
	if err == nil {
		return ""
	}
	text := err.Code
	if err.Message != "" {
		text += ": " + err.Message
	}
	if err.Suggestion != "" {
		text += " — " + err.Suggestion
	}
	return text
}
