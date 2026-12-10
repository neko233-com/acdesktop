package commands

import (
	"strings"
	"testing"
	"time"

	"github.com/neko233-com/acdesktop/internal/args"
	"github.com/neko233-com/acdesktop/internal/contract"
	"github.com/neko233-com/acdesktop/internal/platform"
	"github.com/neko233-com/acdesktop/internal/tree"
)

const testHWND = 4242

// windowStub answers UI Automation calls without a desktop. Setting window to
// nil makes every resolution fail the way an absent application does.
type windowStub struct {
	window   *platform.WindowInfo
	root     *tree.Node
	captured []byte
	alive    bool
	placed   [4]int
	launched string
}

func (s *windowStub) Name() string           { return "stub" }
func (s *windowStub) Status() map[string]any { return map[string]any{"platform": "stub"} }
func (s *windowStub) Apps() ([]platform.App, error) {
	return []platform.App{{Name: "demo.exe", PID: 11, Windows: 1}}, nil
}
func (s *windowStub) Windows() ([]platform.WindowInfo, error) {
	if s.window == nil {
		return nil, nil
	}
	return []platform.WindowInfo{*s.window}, nil
}
func (s *windowStub) ResolveWindow(string, int, uint64) (*platform.WindowInfo, *contract.Error) {
	if s.window == nil {
		return nil, contract.NewError(contract.CodeWindowNotFound, "no visible window matches", nil)
	}
	copy := *s.window
	return &copy, nil
}
func (s *windowStub) Observe(uint64, platform.ObserveOptions) (*tree.Node, bool, error) {
	return s.root, true, nil
}
func (s *windowStub) Act(*tree.Node, platform.Action) (contract.Disposition, *contract.Error) {
	return contract.Safe(), nil
}
func (s *windowStub) Read(*tree.Node, []string) (map[string]any, *contract.Error) {
	return map[string]any{"role": "window"}, nil
}
func (s *windowStub) Release(*tree.Node) {}
func (s *windowStub) Close()             {}
func (s *windowStub) Capture(uint64) ([]byte, tree.Bounds, *contract.Error) {
	return s.captured, tree.Bounds{Width: 2, Height: 2}, nil
}
func (s *windowStub) ReadClipboard() (string, *contract.Error)   { return "stub text", nil }
func (s *windowStub) WriteClipboard(text string) *contract.Error { return nil }

func (s *windowStub) Focus(uint64) *contract.Error { return nil }
func (s *windowStub) Place(_ uint64, x, y, width, height int) *contract.Error {
	s.placed = [4]int{x, y, width, height}
	return nil
}
func (s *windowStub) Show(_ uint64, state string) *contract.Error {
	if state != "minimize" && state != "maximize" && state != "restore" {
		return contract.NewError(contract.CodeInvalidArgs, "bad state", nil)
	}
	return nil
}
func (s *windowStub) CloseWindow(uint64) *contract.Error { return nil }
func (s *windowStub) CloseApp(int) (int, *contract.Error) {
	return 2, nil
}
func (s *windowStub) Alive(int) bool { return s.alive }
func (s *windowStub) Launch(target string, _ []string) (int, *contract.Error) {
	s.launched = target
	if s.window != nil {
		return s.window.PID, nil
	}
	return 99, nil
}

func liveWindow() *platform.WindowInfo {
	return &platform.WindowInfo{ID: testHWND, Title: "Demo Window", App: "demo.exe", PID: 11}
}

func contextWith(stub *windowStub) *Context {
	return &Context{Adapter: stub, Namespace: "default"}
}

func flagsOf(t *testing.T, tokens ...string) *args.Flags {
	t.Helper()
	parsed, err := args.Parse(tokens)
	if err != nil {
		t.Fatalf("parsing %v failed: %v", tokens, err)
	}
	return parsed
}

func TestWaitSucceedsOnPresentWindow(t *testing.T) {
	stub := &windowStub{window: liveWindow()}
	envelope := WaitCommand(contextWith(stub), flagsOf(t, "--app", "demo", "--timeout-ms", "800"))
	if !envelope.OK {
		t.Fatalf("wait should satisfy immediately, got %+v", envelope.Error)
	}
	data := envelope.Data.(map[string]any)
	if data["satisfied"] != true || data["hwnd"] != uint64(testHWND) {
		t.Fatalf("unexpected wait data: %+v", data)
	}
}

func TestWaitGoneSatisfiesWhenAbsent(t *testing.T) {
	stub := &windowStub{}
	envelope := WaitCommand(contextWith(stub), flagsOf(t, "--app", "gone", "--gone", "--timeout-ms", "400"))
	if !envelope.OK {
		t.Fatalf("wait --gone should succeed for an absent window, got %+v", envelope.Error)
	}
}

func TestWaitTimesOutOnAbsentWindow(t *testing.T) {
	stub := &windowStub{}
	started := time.Now()
	envelope := WaitCommand(contextWith(stub), flagsOf(t, "--app", "gone", "--timeout-ms", "300"))
	if envelope.OK || envelope.Error.Code != contract.CodeTimeout {
		t.Fatalf("expected TIMEOUT, got %+v", envelope)
	}
	if time.Since(started) < 300*time.Millisecond {
		t.Fatalf("wait returned before its deadline: %v", time.Since(started))
	}
}

func TestWaitFindsElementByText(t *testing.T) {
	root := &tree.Node{Role: "window", Name: "Demo", Children: []*tree.Node{{Role: "button", Name: "Save changes"}}}
	stub := &windowStub{window: liveWindow(), root: root}
	envelope := WaitCommand(contextWith(stub), flagsOf(t, "--app", "demo", "--containing", "save", "--timeout-ms", "500"))
	if !envelope.OK {
		t.Fatalf("wait should find the button, got %+v", envelope.Error)
	}
	data := envelope.Data.(map[string]any)
	if data["condition"] != "element_present" {
		t.Fatalf("unexpected condition: %+v", data)
	}
}

func TestScreenshotWritesPNG(t *testing.T) {
	stub := &windowStub{window: liveWindow(), captured: []byte("\x89PNG\r\n\x1a\npayload")}
	out := t.TempDir() + "/shot.png"
	envelope := ScreenshotCommand(contextWith(stub), flagsOf(t, "--app", "demo", "--out", out))
	if !envelope.OK {
		t.Fatalf("screenshot failed: %+v", envelope.Error)
	}
	data := envelope.Data.(map[string]any)
	if data["bytes"] != len(stub.captured) {
		t.Fatalf("byte count mismatch: %+v", data)
	}
	if !strings.HasSuffix(data["path"].(string), "shot.png") {
		t.Fatalf("path not reported: %+v", data)
	}
}

func TestClipboardRoundTripThroughAdapter(t *testing.T) {
	stub := &windowStub{}
	context := contextWith(stub)

	read := ClipboardCommand(context, flagsOf(t, "get"))
	if !read.OK {
		t.Fatalf("clipboard get failed: %+v", read.Error)
	}
	if read.Data.(map[string]any)["text"] != "stub text" {
		t.Fatalf("unexpected clipboard text: %+v", read.Data)
	}

	missing := ClipboardCommand(context, flagsOf(t, "set"))
	if missing.OK || missing.Error.Code != contract.CodeInvalidArgs {
		t.Fatalf("clipboard set without --text must be INVALID_ARGS, got %+v", missing)
	}

	empty := ClipboardCommand(context, flagsOf(t, "set", "--text", ""))
	if !empty.OK {
		t.Fatalf("clipboard set must accept an empty string: %+v", empty.Error)
	}

	unknown := ClipboardCommand(context, flagsOf(t, "append"))
	if unknown.OK || unknown.Error.Code != contract.CodeInvalidArgs {
		t.Fatalf("unknown clipboard action must be INVALID_ARGS, got %+v", unknown)
	}
}
