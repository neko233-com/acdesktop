package commands

import (
	"testing"

	"github.com/neko233-com/acdesktop/internal/args"
	"github.com/neko233-com/acdesktop/internal/contract"
)

func TestFocusWindowReportsFocused(t *testing.T) {
	stub := &windowStub{window: liveWindow()}
	envelope := FocusWindow(contextWith(stub), flagsOf(t, "--app", "demo"))
	if !envelope.OK {
		t.Fatalf("focus-window failed: %+v", envelope.Error)
	}
	if envelope.Data.(map[string]any)["state"] != "focused" {
		t.Fatalf("unexpected data: %+v", envelope.Data)
	}
}

func TestMoveWindowNeedsCoordinates(t *testing.T) {
	stub := &windowStub{window: liveWindow()}
	envelope := MoveWindow(contextWith(stub), flagsOf(t, "--app", "demo"))
	if envelope.OK || envelope.Error.Code != contract.CodeInvalidArgs {
		t.Fatalf("move-window without coordinates must be INVALID_ARGS, got %+v", envelope)
	}
}

func TestMoveWindowKeepsSize(t *testing.T) {
	stub := &windowStub{window: liveWindow()}
	envelope := MoveWindow(contextWith(stub), flagsOf(t, "--app", "demo", "--x", "120", "--y", "80"))
	if !envelope.OK {
		t.Fatalf("move-window failed: %+v", envelope.Error)
	}
	if stub.placed != [4]int{120, 80, 0, 0} {
		t.Fatalf("move must not resize, placed=%v", stub.placed)
	}
}

func TestResizeWindowFillsMissingEdge(t *testing.T) {
	win := liveWindow()
	win.Bounds.Width, win.Bounds.Height = 800, 600
	stub := &windowStub{window: win}
	envelope := ResizeWindow(contextWith(stub), flagsOf(t, "--app", "demo", "--width", "1024"))
	if !envelope.OK {
		t.Fatalf("resize-window failed: %+v", envelope.Error)
	}
	if stub.placed != [4]int{0, 0, 1024, 600} {
		t.Fatalf("resize must keep the missing edge, placed=%v", stub.placed)
	}
}

func TestResizeWindowNeedsASize(t *testing.T) {
	stub := &windowStub{window: liveWindow()}
	envelope := ResizeWindow(contextWith(stub), flagsOf(t, "--app", "demo"))
	if envelope.OK || envelope.Error.Code != contract.CodeInvalidArgs {
		t.Fatalf("resize-window without size must be INVALID_ARGS, got %+v", envelope)
	}
}

func TestWindowStateCommands(t *testing.T) {
	cases := map[string]func(*Context, *args.Flags) contract.Envelope{
		"minimize": MinimizeWindow,
		"maximize": MaximizeWindow,
		"restore":  RestoreWindow,
	}
	for state, handler := range cases {
		stub := &windowStub{window: liveWindow()}
		envelope := handler(contextWith(stub), flagsOf(t, "--app", "demo"))
		if !envelope.OK {
			t.Fatalf("%s failed: %+v", state, envelope.Error)
		}
		if envelope.Data.(map[string]any)["state"] != state {
			t.Fatalf("%s reported the wrong state: %+v", state, envelope.Data)
		}
	}
}

func TestCloseAppReportsWhetherItExited(t *testing.T) {
	running := &windowStub{window: liveWindow(), alive: true}
	envelope := CloseApp(contextWith(running), flagsOf(t, "--app", "demo"))
	if !envelope.OK {
		t.Fatalf("close-app failed: %+v", envelope.Error)
	}
	if envelope.Data.(map[string]any)["still_running"] != true {
		t.Fatalf("a live process must report still_running: %+v", envelope.Data)
	}

	exited := &windowStub{window: liveWindow(), alive: false}
	envelope = CloseApp(contextWith(exited), flagsOf(t, "--app", "demo"))
	if envelope.Data.(map[string]any)["state"] != "closed" {
		t.Fatalf("an exited process must report closed: %+v", envelope.Data)
	}
}

func TestLaunchNeedsATarget(t *testing.T) {
	stub := &windowStub{}
	envelope := LaunchApp(contextWith(stub), flagsOf(t))
	if envelope.OK || envelope.Error.Code != contract.CodeInvalidArgs {
		t.Fatalf("launch without a target must be INVALID_ARGS, got %+v", envelope)
	}
}

func TestLaunchWaitsForTheWindow(t *testing.T) {
	stub := &windowStub{window: liveWindow()}
	envelope := LaunchApp(contextWith(stub), flagsOf(t, "demo.exe", "--wait", "--timeout-ms", "500"))
	if !envelope.OK {
		t.Fatalf("launch failed: %+v", envelope.Error)
	}
	data := envelope.Data.(map[string]any)
	if stub.launched != "demo.exe" || data["hwnd"] != uint64(testHWND) {
		t.Fatalf("launch did not return the started window: %+v", data)
	}
}

func TestLaunchWithoutWaitSkipsTheWindow(t *testing.T) {
	stub := &windowStub{window: liveWindow()}
	envelope := LaunchApp(contextWith(stub), flagsOf(t, "demo.exe"))
	if !envelope.OK {
		t.Fatalf("launch failed: %+v", envelope.Error)
	}
	if _, present := envelope.Data.(map[string]any)["hwnd"]; present {
		t.Fatalf("launch without --wait must not report a window: %+v", envelope.Data)
	}
}
