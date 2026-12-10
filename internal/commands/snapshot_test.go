package commands

import (
	"testing"

	"github.com/neko233-com/acdesktop/internal/tree"
)

func sampleTree() *tree.Node {
	return &tree.Node{
		Role: "window",
		Name: "Editor",
		Children: []*tree.Node{
			{Role: "pane", Name: "toolbar", Children: []*tree.Node{
				{Role: "button", Name: "Save"},
				{Role: "button", Name: "Save"},
			}},
			{Role: "edit", Name: "Body"},
			{Role: "text", Name: "status"},
		},
	}
}

func TestAssignRefsMarksTwins(t *testing.T) {
	root := sampleTree()
	entries, ordinal := assignRefs(root, "abc", identityCounts(root), 0)
	if ordinal != 3 || len(entries) != 3 {
		t.Fatalf("ordinal=%d entries=%d", ordinal, len(entries))
	}
	for _, entry := range entries {
		if entry.Name == "Save" && entry.Unique {
			t.Fatal("identical twins must not be recorded as unique")
		}
		if entry.Name == "Body" && !entry.Unique {
			t.Fatal("a single element must be recorded as unique")
		}
	}
}

func TestPresentInteractiveDropsInertBranches(t *testing.T) {
	root := sampleTree()
	entries, _ := assignRefs(root, "abc", identityCounts(root), 0)
	if len(entries) == 0 {
		t.Fatal("no refs assigned")
	}
	out := present(root, presentOptions{interactiveOnly: true})
	if got := refCount(out); got != 3 {
		t.Fatalf("interactive refs = %d", got)
	}
	if out.Find(func(n *tree.Node) bool { return n.Role == "text" }) != nil {
		t.Fatal("inert text node must be dropped")
	}
}

func TestPresentSkeletonCutsDepth(t *testing.T) {
	root := sampleTree()
	assignRefs(root, "abc", identityCounts(root), 0)
	out := present(root, presentOptions{skeleton: true})
	if len(out.Children) != 3 {
		t.Fatalf("skeleton must keep the first level, kept %d", len(out.Children))
	}
	for _, child := range out.Children {
		if child.Name == "toolbar" && (!child.SubtreeTruncated || child.ChildrenCount != 2) {
			t.Fatalf("cut branch reports children_count=%d truncated=%v", child.ChildrenCount, child.SubtreeTruncated)
		}
	}
}

func TestPresentCompactOmitsBounds(t *testing.T) {
	root := sampleTree()
	root.Bounds = &tree.Bounds{X: 1, Y: 2, Width: 3, Height: 4}
	assignRefs(root, "abc", identityCounts(root), 0)
	if present(root, presentOptions{}).Bounds == nil {
		t.Fatal("bounds must survive a default snapshot")
	}
	if present(root, presentOptions{compact: true}).Bounds != nil {
		t.Fatal("compact must omit bounds")
	}
}
