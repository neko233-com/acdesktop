package refs

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"strings"

	"github.com/neko233-com/acdesktop/internal/contract"
	"github.com/neko233-com/acdesktop/internal/state"
	"github.com/neko233-com/acdesktop/internal/tree"
)

const alphabet = "0123456789abcdefghijklmnopqrstuvwxyz"

func SnapshotID() string {
	buf := make([]byte, 8)
	for i := range buf {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(alphabet))))
		if err != nil {
			buf[i] = alphabet[i%len(alphabet)]
			continue
		}
		buf[i] = alphabet[n.Int64()]
	}
	return string(buf)
}

// Entry is the capture proof for one ref. Only these fields may be compared
// when a ref is resolved again: never control values or bounds.
type Entry struct {
	Ref         string `json:"ref"`
	Role        string `json:"role"`
	NativeID    string `json:"native_id,omitempty"`
	Name        string `json:"name,omitempty"`
	Description string `json:"description,omitempty"`
	Unique      bool   `json:"unique"`
}

type Map struct {
	SnapshotID  string  `json:"snapshot_id"`
	Namespace   string  `json:"namespace"`
	Platform    string  `json:"platform"`
	PID         int     `json:"pid"`
	HWND        uint64  `json:"hwnd"`
	App         string  `json:"app"`
	WindowTitle string  `json:"window_title"`
	CreatedAt   string  `json:"created_at"`
	Complete    bool    `json:"complete"`
	Entries     []Entry `json:"entries"`

	index map[string]int
}

func (m *Map) Entry(ref string) (Entry, bool) {
	if m.index == nil {
		m.index = make(map[string]int, len(m.Entries))
		for i, e := range m.Entries {
			m.index[e.Ref] = i
		}
	}
	i, ok := m.index[ref]
	if !ok {
		return Entry{}, false
	}
	return m.Entries[i], true
}

// Qualify builds the only ref form accepted as input: @<snapshot_id>:e<N>.
func Qualify(snapshotID string, ordinal int) string {
	return fmt.Sprintf("@%s:e%d", snapshotID, ordinal)
}

// SplitRef validates a qualified ref and returns its snapshot id and ordinal.
func SplitRef(ref string) (string, int, bool) {
	if !strings.HasPrefix(ref, "@") {
		return "", 0, false
	}
	body := ref[1:]
	idx := strings.LastIndex(body, ":e")
	if idx <= 0 {
		return "", 0, false
	}
	snapshot, ordinal := body[:idx], body[idx+2:]
	if ordinal == "" {
		return "", 0, false
	}
	ordinalValue := 0
	for _, r := range ordinal {
		if r < '0' || r > '9' {
			return "", 0, false
		}
		ordinalValue = ordinalValue*10 + int(r-'0')
	}
	return snapshot, ordinalValue, true
}

func Save(namespace string, m *Map) error {
	dir, err := state.SnapshotsDir(namespace)
	if err != nil {
		return err
	}
	target := filepath.Join(dir, m.SnapshotID)
	if err := os.MkdirAll(target, 0o755); err != nil {
		return err
	}
	blob, err := json.Marshal(m)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(target, "refmap.json"), blob, 0o644)
}

func Load(namespace, snapshotID string) (*Map, error) {
	dir, err := state.SnapshotsDir(namespace)
	if err != nil {
		return nil, err
	}
	blob, err := os.ReadFile(filepath.Join(dir, snapshotID, "refmap.json"))
	if err != nil {
		return nil, err
	}
	var m Map
	if err := json.Unmarshal(blob, &m); err != nil {
		return nil, err
	}
	return &m, nil
}

// LoadRef resolves the snapshot a qualified ref belongs to.
func LoadRef(namespace, ref string) (*Map, Entry, *contract.Error) {
	snapshotID, _, ok := SplitRef(ref)
	if !ok {
		return nil, Entry{}, contract.NewError(contract.CodeInvalidArgs,
			"a ref must be snapshot-qualified, for example @s8f3k2p9:e1", map[string]any{"ref": ref})
	}
	m, err := Load(namespace, snapshotID)
	if err != nil {
		return nil, Entry{}, contract.NewError(contract.CodeSnapshotNotFound,
			"snapshot "+snapshotID+" is not stored for this session",
			map[string]any{"snapshot_id": snapshotID, "kind": "snapshot_expired", "retryable": false})
	}
	entry, ok := m.Entry(ref)
	if !ok {
		return nil, Entry{}, contract.NewError(contract.CodeStaleRef,
			ref+" not found in current RefMap",
			map[string]any{"ref": ref, "kind": "saved_ref_absent", "retryable": false})
	}
	return m, entry, nil
}

func stale(ref string) *contract.Error {
	return contract.NewError(contract.CodeStaleRef,
		ref+" no longer matches a live element; take a fresh snapshot",
		map[string]any{"ref": ref, "kind": "saved_ref_absent", "retryable": false})
}

func ambiguous(ref string, kind string) *contract.Error {
	err := contract.NewError(contract.CodeAmbiguousTarget,
		ref+" cannot be identified unambiguously in the window",
		map[string]any{"ref": ref, "kind": kind, "retryable": false})
	err.Suggestion = "Snapshot again and act on a control that is unique in the window"
	return err
}

// Resolve re-identifies a captured element over one complete observation of
// its window. Zero live matches is STALE_REF, two or more is AMBIGUOUS_TARGET,
// and a ref that was not proven unique at capture is refused without searching.
func Resolve(ref string, entry Entry, root *tree.Node) (*tree.Node, *contract.Error) {
	if !entry.Unique {
		return nil, ambiguous(ref, "identity_not_unique")
	}
	var matches []*tree.Node
	tree.Walk(root, func(n *tree.Node) bool {
		if n.Role == entry.Role && n.NativeID == entry.NativeID && n.Name == entry.Name {
			matches = append(matches, n)
			return len(matches) < 2
		}
		return true
	})
	switch len(matches) {
	case 0:
		return nil, stale(ref)
	case 1:
		return matches[0], nil
	default:
		return nil, ambiguous(ref, "saved_ref_ambiguous")
	}
}
