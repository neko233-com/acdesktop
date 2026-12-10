package commands

import (
	"github.com/neko233-com/acdesktop/internal/args"
	"github.com/neko233-com/acdesktop/internal/contract"
	"github.com/neko233-com/acdesktop/skills"
)

func SkillsCommand(_ *Context, f *args.Flags) contract.Envelope {
	if len(f.Pos) == 0 || f.Pos[0] != "get" {
		return contract.Failure("skills", mustArgs("skills needs the form: skills get <desktop|platform|windows|macos|linux> [reference]"))
	}
	name := "desktop"
	reference := ""
	if len(f.Pos) > 1 {
		name = f.Pos[1]
	}
	if len(f.Pos) > 2 {
		reference = f.Pos[2]
	}
	text, err := skills.Get(name, reference)
	if err != nil {
		return contract.Failure("skills", contract.NewError(contract.CodeInvalidArgs, err.Error(), nil))
	}
	return contract.Success("skills", map[string]any{
		"skill":      name,
		"reference":  reference,
		"references": skills.Names(),
		"content":    text,
	})
}
