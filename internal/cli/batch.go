package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"

	"github.com/neko233-com/acdesktop/internal/args"
	"github.com/neko233-com/acdesktop/internal/commands"
	"github.com/neko233-com/acdesktop/internal/contract"
)

func readFile(path string) ([]byte, error) { return os.ReadFile(path) }

type batchEntry struct {
	Command string
	Args    []string
	Flags   map[string]any
}

// UnmarshalJSON accepts both shapes agents write: flags at the top level beside
// "command", and flags nested under "flags". Anything that is not command or
// args is a flag.
func (e *batchEntry) UnmarshalJSON(raw []byte) error {
	fields := map[string]json.RawMessage{}
	if err := json.Unmarshal(raw, &fields); err != nil {
		return err
	}
	e.Flags = map[string]any{}
	for key, value := range fields {
		switch key {
		case "command":
			if err := json.Unmarshal(value, &e.Command); err != nil {
				return err
			}
		case "args":
			if err := json.Unmarshal(value, &e.Args); err != nil {
				return err
			}
		case "flags":
			nested := map[string]any{}
			if err := json.Unmarshal(value, &nested); err != nil {
				return err
			}
			for name, flagValue := range nested {
				e.Flags[name] = flagValue
			}
		default:
			var decoded any
			if err := json.Unmarshal(value, &decoded); err != nil {
				return err
			}
			e.Flags[key] = decoded
		}
	}
	return nil
}

// BatchCommand executes many commands from one process, in order, sharing the
// adapter and the session namespace. Each entry runs through the same handler
// the CLI uses, so batch is not a second command surface.
func BatchCommand(ctx *commands.Context, flags *args.Flags) contract.Envelope {
	if flags == nil {
		flags, _ = args.Parse(nil)
	}
	raw, readErr := batchPayload(ctx, flags)
	if readErr != nil {
		return contract.Failure("batch", readErr)
	}
	entries, parseErr := decodeBatch(raw)
	if parseErr != nil {
		return contract.Failure("batch", parseErr)
	}
	if len(entries) == 0 {
		return contract.Failure("batch", contract.NewError(contract.CodeInvalidArgs, "batch input contains no commands", nil))
	}

	results := make([]contract.Envelope, 0, len(entries))
	failed := 0
	for index, entry := range entries {
		envelope := runBatchEntry(ctx, entry, index)
		if !envelope.OK {
			failed++
		}
		results = append(results, envelope)
	}
	if failed > 0 {
		envelope := contract.Failure("batch", contract.NewError(contract.CodeActionFailed,
			fmt.Sprintf("%d of %d batched commands failed", failed, len(entries)), nil))
		envelope.Data = map[string]any{"count": len(entries), "failed": failed, "results": results}
		return envelope
	}
	return contract.Success("batch", map[string]any{"count": len(entries), "failed": 0, "results": results})
}

func batchPayload(ctx *commands.Context, flags *args.Flags) ([]byte, *contract.Error) {
	if path := flags.Str("file"); path != "" {
		raw, err := readFile(path)
		if err != nil {
			return nil, contract.NewError(contract.CodeInvalidArgs, "reading the batch file failed: "+err.Error(),
				map[string]any{"file": path})
		}
		return raw, nil
	}
	if ctx.Stdin == nil {
		return nil, contract.NewError(contract.CodeInvalidArgs, "batch needs --file or JSON on stdin", nil)
	}
	raw, err := io.ReadAll(io.LimitReader(ctx.Stdin, 8<<20))
	if err != nil {
		return nil, contract.NewError(contract.CodeInvalidArgs, "reading batch input from stdin failed: "+err.Error(), nil)
	}
	if len(raw) == 0 {
		return nil, contract.NewError(contract.CodeInvalidArgs, "batch needs --file or JSON on stdin", nil)
	}
	return raw, nil
}

func decodeBatch(raw []byte) ([]batchEntry, *contract.Error) {
	var list []batchEntry
	if err := json.Unmarshal(raw, &list); err == nil {
		return list, nil
	}
	var wrapper struct {
		Commands []batchEntry `json:"commands"`
	}
	if err := json.Unmarshal(raw, &wrapper); err != nil {
		return nil, contract.NewError(contract.CodeInvalidArgs,
			"batch input must be a JSON array of commands, or {\"commands\": [...]}", nil)
	}
	return wrapper.Commands, nil
}

func runBatchEntry(ctx *commands.Context, entry batchEntry, index int) contract.Envelope {
	if entry.Command == "" {
		return contract.Failure("", contract.NewError(contract.CodeInvalidArgs,
			fmt.Sprintf("batch entry %d has no command", index), map[string]any{"index": index}))
	}
	if entry.Command == "batch" || entry.Command == "gui" {
		return contract.Failure(entry.Command, contract.NewError(contract.CodeInvalidArgs,
			"batch cannot run "+entry.Command, map[string]any{"index": index}))
	}
	handler, ok := handlers[entry.Command]
	if !ok {
		return contract.Failure(entry.Command, contract.NewError(contract.CodeInvalidArgs,
			fmt.Sprintf("unknown command %q", entry.Command),
			map[string]any{"commands": commandNames(), "index": index}))
	}
	tokens, tokenErr := tokensForEntry(entry)
	if tokenErr != nil {
		return contract.Failure(entry.Command, tokenErr)
	}
	parsed, parseErr := args.Parse(tokens)
	if parseErr != nil {
		return contract.Failure(entry.Command, contract.NewError(contract.CodeInvalidArgs, parseErr.Error(),
			map[string]any{"index": index}))
	}
	envelope := handler(ctx, parsed)
	envelope.Command = entry.Command
	return envelope
}

// tokensForEntry rebuilds argv from JSON so a batched command sees exactly the
// flags a shell invocation would have produced.
func tokensForEntry(entry batchEntry) ([]string, *contract.Error) {
	keys := make([]string, 0, len(entry.Flags))
	for key := range entry.Flags {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	tokens := make([]string, 0, len(keys)*2+len(entry.Args))
	for _, key := range keys {
		value := entry.Flags[key]
		switch typed := value.(type) {
		case nil:
			continue
		case bool:
			if typed {
				tokens = append(tokens, "--"+key)
			}
		case string:
			tokens = append(tokens, "--"+key, typed)
		case float64:
			tokens = append(tokens, "--"+key, numberToken(typed))
		case []any:
			for _, item := range typed {
				tokens = append(tokens, "--"+key, fmt.Sprint(item))
			}
		default:
			return nil, contract.NewError(contract.CodeInvalidArgs,
				fmt.Sprintf("flag %q has an unsupported JSON value", key), map[string]any{"flag": key})
		}
	}
	return append(tokens, entry.Args...), nil
}

func numberToken(value float64) string {
	if value == float64(int64(value)) {
		return strconv.FormatInt(int64(value), 10)
	}
	return strconv.FormatFloat(value, 'f', -1, 64)
}
