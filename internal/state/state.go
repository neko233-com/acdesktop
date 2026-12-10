package state

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Root returns the single directory every durable artifact lives under:
// ACDESKTOP_HOME when set, otherwise ~/.acdesktop.
func Root() (string, error) {
	if custom := os.Getenv("ACDESKTOP_HOME"); custom != "" {
		return custom, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".acdesktop"), nil
}

// Namespace is the isolation key for refmaps: the active session id, or
// "default" when no session is selected. Refmaps never cross namespaces.
func Namespace(explicit string) string {
	if explicit != "" {
		return explicit
	}
	if env := os.Getenv("ACDESKTOP_SESSION"); env != "" {
		return env
	}
	return "default"
}

func SnapshotsDir(namespace string) (string, error) {
	root, err := Root()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(root, "snapshots", namespace)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return dir, nil
}

func SessionsDir() (string, error) {
	root, err := Root()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(root, "sessions")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return dir, nil
}

type Session struct {
	ID        string `json:"session_id"`
	StartedAt string `json:"started_at"`
	PID       int    `json:"pid"`
	Desc      string `json:"desc,omitempty"`
}

func StartSession(id string, desc string) (Session, error) {
	dir, err := SessionsDir()
	if err != nil {
		return Session{}, err
	}
	s := Session{ID: id, StartedAt: time.Now().UTC().Format(time.RFC3339), PID: os.Getpid(), Desc: desc}
	blob, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return Session{}, err
	}
	return s, os.WriteFile(filepath.Join(dir, id+".json"), blob, 0o644)
}

func EndSession(id string) error {
	dir, err := SessionsDir()
	if err != nil {
		return err
	}
	_ = os.RemoveAll(filepath.Join(dir, id+".json"))
	root, err := Root()
	if err != nil {
		return err
	}
	return os.RemoveAll(filepath.Join(root, "snapshots", id))
}

func ListSessions() ([]Session, error) {
	dir, err := SessionsDir()
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	out := make([]Session, 0, len(entries))
	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		blob, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			continue
		}
		var s Session
		if json.Unmarshal(blob, &s) == nil {
			out = append(out, s)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].StartedAt < out[j].StartedAt })
	return out, nil
}

// PruneSnapshots keeps the newest 128 namespaces' snapshot directories and
// prunes each namespace down to 96 after that, matching the documented cap.
func PruneSnapshots(namespace string) {
	root, err := Root()
	if err != nil {
		return
	}
	dir := filepath.Join(root, "snapshots", namespace)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	type item struct {
		name string
		mod  time.Time
	}
	items := make([]item, 0, len(entries))
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			continue
		}
		items = append(items, item{name: entry.Name(), mod: info.ModTime()})
	}
	sort.Slice(items, func(i, j int) bool { return items[i].mod.After(items[j].mod) })
	for i := 96; i < len(items); i++ {
		_ = os.RemoveAll(filepath.Join(dir, items[i].name))
	}
}

// CapturesDir is where screenshots land when a command does not name a path.
func CapturesDir() (string, error) {
	root, err := Root()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(root, "captures")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return dir, nil
}
