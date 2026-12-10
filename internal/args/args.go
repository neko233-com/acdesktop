package args

import (
	"fmt"
	"strconv"
	"strings"
)

type kind int

const (
	boolFlag kind = iota
	valueFlag
)

type spec struct {
	name string
	kind kind
}

var specs = map[string]spec{
	"app":         {"app", valueFlag},
	"pid":         {"pid", valueFlag},
	"hwnd":        {"hwnd", valueFlag},
	"session":     {"session", valueFlag},
	"desc":        {"desc", valueFlag},
	"timeout-ms":  {"timeout-ms", valueFlag},
	"depth":       {"depth", valueFlag},
	"root":        {"root", valueFlag},
	"text":        {"text", valueFlag},
	"role":        {"role", valueFlag},
	"name":        {"name", valueFlag},
	"containing":  {"containing", valueFlag},
	"limit":       {"limit", valueFlag},
	"index":       {"index", valueFlag},
	"ref":         {"ref", valueFlag},
	"field":       {"field", valueFlag},
	"xy":          {"xy", valueFlag},
	"window":      {"window", valueFlag},
	"out":         {"out", valueFlag},
	"file":        {"file", valueFlag},
	"program":     {"program", valueFlag},
	"args":        {"args", valueFlag},
	"x":           {"x", valueFlag},
	"y":           {"y", valueFlag},
	"width":       {"width", valueFlag},
	"height":      {"height", valueFlag},
	"compact":     {"compact", boolFlag},
	"headed":      {"headed", boolFlag},
	"json":        {"json", boolFlag},
	"help":        {"help", boolFlag},
	"h":           {"help", boolFlag},
	"interactive": {"interactive", boolFlag},
	"i":           {"interactive", boolFlag},
	"skeleton":    {"skeleton", boolFlag},
	"value-only":  {"value-only", boolFlag},
	"force":       {"force", boolFlag},
	"gone":        {"gone", boolFlag},
	"wait":        {"wait", boolFlag},
}

// Flags is the parsed argument view a command reads. Unknown flags are refused
// instead of ignored so a typo cannot silently change an action.
type Flags struct {
	values map[string]string
	bools  map[string]bool
	dash   map[string]bool
	Pos    []string
}

func Parse(tokens []string) (*Flags, error) {
	f := &Flags{values: map[string]string{}, bools: map[string]bool{}, dash: map[string]bool{}}
	for i := 0; i < len(tokens); i++ {
		token := tokens[i]
		if token == "--" {
			f.Pos = append(f.Pos, tokens[i+1:]...)
			break
		}
		if len(token) < 2 || token[0] != '-' {
			f.Pos = append(f.Pos, token)
			continue
		}
		name := strings.TrimLeft(token, "-")
		inline := ""
		hasInline := false
		if idx := strings.Index(name, "="); idx >= 0 {
			name, inline, hasInline = name[:idx], name[idx+1:], true
		}
		entry, ok := specs[name]
		if !ok {
			return nil, fmt.Errorf("unknown flag %q", token)
		}
		f.dash[name] = true
		switch entry.kind {
		case boolFlag:
			if hasInline {
				parsed, err := strconv.ParseBool(inline)
				if err != nil {
					return nil, fmt.Errorf("flag --%s expects true or false", name)
				}
				f.bools[entry.name] = parsed
				continue
			}
			f.bools[entry.name] = true
		default:
			if hasInline {
				f.values[entry.name] = inline
				continue
			}
			if i+1 >= len(tokens) {
				return nil, fmt.Errorf("flag --%s needs a value", name)
			}
			i++
			f.values[entry.name] = tokens[i]
		}
	}
	return f, nil
}

func (f *Flags) Str(name string) string { return f.values[name] }

func (f *Flags) Has(name string) bool { return f.dash[name] }

func (f *Flags) Bool(name string) bool { return f.bools[name] }

func (f *Flags) Int(name string, fallback int) int {
	raw, ok := f.values[name]
	if !ok || raw == "" {
		return fallback
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return value
}
