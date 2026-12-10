package cli

import (
	"strings"
	"testing"

	"github.com/neko233-com/acdesktop/internal/args"
	"github.com/neko233-com/acdesktop/internal/commands"
	"github.com/neko233-com/acdesktop/internal/contract"
	"github.com/neko233-com/acdesktop/internal/platform"
	"github.com/neko233-com/acdesktop/internal/tree"
)

type batchStub struct{}

func (batchStub) Name() string                            { return "stub" }
func (batchStub) Status() map[string]any                  { return map[string]any{"platform": "stub"} }
func (batchStub) Apps() ([]platform.App, error)           { return nil, nil }
func (batchStub) Windows() ([]platform.WindowInfo, error) { return nil, nil }
func (batchStub) ResolveWindow(string, int, uint64) (*platform.WindowInfo, *contract.Error) {
	return nil, contract.NewError(contract.CodeWindowNotFound, "no window", nil)
}
func (batchStub) Observe(uint64, platform.ObserveOptions) (*tree.Node, bool, error) {
	return nil, false, nil
}
func (batchStub) Act(*tree.Node, platform.Action) (contract.Disposition, *contract.Error) {
	return contract.Safe(), nil
}
func (batchStub) Read(*tree.Node, []string) (map[string]any, *contract.Error) { return nil, nil }
func (batchStub) Release(*tree.Node)                                          {}
func (batchStub) Close()                                                      {}

func batchContext(input string) *commands.Context {
	return &commands.Context{Adapter: batchStub{}, Namespace: "default", Stdin: strings.NewReader(input)}
}

func emptyFlags(t *testing.T) *args.Flags {
	t.Helper()
	parsed, err := args.Parse(nil)
	if err != nil {
		t.Fatalf("parsing empty flags failed: %v", err)
	}
	return parsed
}

func TestBatchRunsTopLevelFlags(t *testing.T) {
	input := `[{"command":"status"},{"command":"apps"}]`
	envelope := BatchCommand(batchContext(input), emptyFlags(t))
	if !envelope.OK {
		t.Fatalf("batch should succeed: %+v", envelope.Error)
	}
	data := envelope.Data.(map[string]any)
	if data["count"] != 2 || data["failed"] != 0 {
		t.Fatalf("unexpected counters: %+v", data)
	}
	results := data["results"].([]contract.Envelope)
	if results[0].Command != "status" || results[1].Command != "apps" {
		t.Fatalf("batch ran the wrong commands: %+v", results)
	}
}

func TestBatchAcceptsNestedFlagsAndWrapper(t *testing.T) {
	input := `{"commands":[{"command":"windows","flags":{"session":"s1"}}]}`
	envelope := BatchCommand(batchContext(input), emptyFlags(t))
	if !envelope.OK {
		t.Fatalf("wrapped batch should succeed: %+v", envelope.Error)
	}
	if envelope.Data.(map[string]any)["count"] != 1 {
		t.Fatalf("unexpected count: %+v", envelope.Data)
	}
}

func TestBatchReportsFailingEntry(t *testing.T) {
	input := `[{"command":"status"},{"command":"nope"}]`
	envelope := BatchCommand(batchContext(input), emptyFlags(t))
	if envelope.OK {
		t.Fatalf("batch with a failing entry must fail")
	}
	if envelope.Error.Code != contract.CodeActionFailed {
		t.Fatalf("unexpected code: %+v", envelope.Error)
	}
	data := envelope.Data.(map[string]any)
	if data["failed"] != 1 {
		t.Fatalf("unexpected failed count: %+v", data)
	}
}

func TestBatchRefusesRecursion(t *testing.T) {
	input := `[{"command":"batch"}]`
	envelope := BatchCommand(batchContext(input), emptyFlags(t))
	if envelope.OK {
		t.Fatalf("nested batch must be refused")
	}
	if envelope.Data.(map[string]any)["failed"] != 1 {
		t.Fatalf("nested batch should count as a failure: %+v", envelope.Data)
	}
}

func TestBatchRejectsEmptyInput(t *testing.T) {
	envelope := BatchCommand(batchContext(""), emptyFlags(t))
	if envelope.OK || envelope.Error.Code != contract.CodeInvalidArgs {
		t.Fatalf("empty batch input must be INVALID_ARGS, got %+v", envelope)
	}
}
