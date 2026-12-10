package gui

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/neko233-com/acdesktop/internal/contract"
	"github.com/neko233-com/acdesktop/internal/platform"
	"github.com/neko233-com/acdesktop/internal/tree"
)

type stubAdapter struct{}

func (stubAdapter) Name() string                            { return "stub" }
func (stubAdapter) Status() map[string]any                  { return map[string]any{} }
func (stubAdapter) Apps() ([]platform.App, error)           { return nil, nil }
func (stubAdapter) Windows() ([]platform.WindowInfo, error) { return nil, nil }
func (stubAdapter) ResolveWindow(string, int, uint64) (*platform.WindowInfo, *contract.Error) {
	return nil, nil
}
func (stubAdapter) Observe(uint64, platform.ObserveOptions) (*tree.Node, bool, error) {
	return nil, false, nil
}
func (stubAdapter) Act(*tree.Node, platform.Action) (contract.Disposition, *contract.Error) {
	return contract.Safe(), nil
}
func (stubAdapter) Read(*tree.Node, []string) (map[string]any, *contract.Error) { return nil, nil }
func (stubAdapter) Release(*tree.Node)                                          {}
func (stubAdapter) Close()                                                      {}

func fixtureModel() *model {
	root := &tree.Node{
		Role: "window",
		Name: "Demo Window",
		Ref:  "@demo0001:e1",
		Children: []*tree.Node{
			{Role: "button", Name: "Save", Ref: "@demo0001:e2"},
			{Role: "edit", Name: "Body", Ref: "@demo0001:e3", Value: "hello"},
		},
	}
	m := &model{
		adapter:        stubAdapter{},
		namespace:      "default",
		windows:        []platform.WindowInfo{{ID: 7, Title: "Demo Window", App: "demo.exe"}},
		selectedWindow: 0,
		root:           root,
		expanded:       map[*tree.Node]bool{root: true},
		treeList:       &ui.ListState{RowHeight: 26},
		splitX:         320,
		splitY:         420,
		status:         "3 节点",
	}
	m.treeList.Selected = &m.selected
	return m
}

func TestViewRendersHeaderAndRows(t *testing.T) {
	m := fixtureModel()
	tester := ui.NewTester(m.view, 1100, 720)

	for _, want := range []string{"acdesktop", "窗口", "demo.exe", "Demo Window", "button", "Save", "edit", "Body"} {
		if !tester.HasText(want) {
			t.Fatalf("view is missing %q; texts=%q", want, tester.Texts())
		}
	}
}

func TestViewSearchFiltersRows(t *testing.T) {
	m := fixtureModel()
	tester := ui.NewTester(m.view, 1100, 720)
	m.query = "save"
	tester.Frame()
	if !tester.HasText("Save") {
		t.Fatal("search must keep the matching row")
	}
	if tester.HasText("Body") {
		t.Fatal("search must hide non-matching rows")
	}
}

func TestSelectedNodeTracksRows(t *testing.T) {
	m := fixtureModel()
	ui.NewTester(m.view, 1100, 720).Frame()
	if len(m.rows) != 3 {
		t.Fatalf("rows = %d", len(m.rows))
	}
	m.selected = 1
	if node := m.selectedNode(); node == nil || node.Name != "Save" {
		t.Fatalf("selected node = %+v", node)
	}
}
