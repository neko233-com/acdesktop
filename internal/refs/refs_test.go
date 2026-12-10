package refs

import (
	"testing"

	"github.com/neko233-com/acdesktop/internal/tree"
)

func TestQualifyAndSplit(t *testing.T) {
	ref := Qualify("s8f3k2p9", 12)
	if ref != "@s8f3k2p9:e12" {
		t.Fatalf("qualify = %q", ref)
	}
	snapshot, ordinal, ok := SplitRef(ref)
	if !ok || snapshot != "s8f3k2p9" || ordinal != 12 {
		t.Fatalf("split = %q %d %v", snapshot, ordinal, ok)
	}
	for _, bad := range []string{"e12", "@e12", "@s8f3k2p9", "@s8f3k2p9:x", "@:e1"} {
		if _, _, ok := SplitRef(bad); ok {
			t.Fatalf("%q should be refused", bad)
		}
	}
}

func TestResolveRequiresUniqueCapture(t *testing.T) {
	root := &tree.Node{Role: "window", Children: []*tree.Node{{Role: "button", Name: "Save"}}}
	entry := Entry{Ref: "@abc:e1", Role: "button", Name: "Save", Unique: false}
	if _, err := Resolve(entry.Ref, entry, root); err == nil || err.Code != "AMBIGUOUS_TARGET" {
		t.Fatalf("unproven identity must be refused, got %v", err)
	}
	entry.Unique = true
	node, err := Resolve(entry.Ref, entry, root)
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if node.Name != "Save" {
		t.Fatalf("resolved %q", node.Name)
	}
}

func TestResolveStaleAndAmbiguous(t *testing.T) {
	entry := Entry{Ref: "@abc:e1", Role: "button", Name: "Save", Unique: true}
	empty := &tree.Node{Role: "window"}
	if _, err := Resolve(entry.Ref, entry, empty); err == nil || err.Code != "STALE_REF" {
		t.Fatalf("absent element must be STALE_REF, got %v", err)
	}
	twins := &tree.Node{Role: "window", Children: []*tree.Node{
		{Role: "button", Name: "Save"},
		{Role: "button", Name: "Save"},
	}}
	if _, err := Resolve(entry.Ref, entry, twins); err == nil || err.Code != "AMBIGUOUS_TARGET" {
		t.Fatalf("twins must be AMBIGUOUS_TARGET, got %v", err)
	}
}

func TestStoreRoundTrip(t *testing.T) {
	t.Setenv("ACDESKTOP_HOME", t.TempDir())
	stored := &Map{SnapshotID: "abc", Namespace: "default", Entries: []Entry{{Ref: "@abc:e1", Role: "button", Name: "OK", Unique: true}}}
	if err := Save("default", stored); err != nil {
		t.Fatalf("save: %v", err)
	}
	loaded, entry, err := LoadRef("default", "@abc:e1")
	if err != nil {
		t.Fatalf("load ref: %v", err)
	}
	if loaded.SnapshotID != "abc" || entry.Name != "OK" {
		t.Fatalf("round trip = %+v %+v", loaded, entry)
	}
	if _, _, err := LoadRef("default", "@zzz:e1"); err == nil || err.Code != "SNAPSHOT_NOT_FOUND" {
		t.Fatalf("unknown snapshot must be SNAPSHOT_NOT_FOUND, got %v", err)
	}
}
