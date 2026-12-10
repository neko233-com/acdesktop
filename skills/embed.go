// Package skills embeds the agent-facing skills so the binary can print them.
package skills

import (
	"embed"
	"fmt"
	"strings"
)

//go:embed acdesktop acdesktop-windows acdesktop-macos acdesktop-linux acdesktop-ffi
var content embed.FS

// Get returns the skill text for a name: desktop, platform, ffi, or a
// reference file inside the desktop skill.
func Get(name string, reference string) (string, error) {
	var path string
	switch strings.ToLower(name) {
	case "", "desktop":
		path = "acdesktop/SKILL.md"
	case "platform":
		path = "acdesktop-windows/SKILL.md"
	case "macos":
		path = "acdesktop-macos/SKILL.md"
	case "linux":
		path = "acdesktop-linux/SKILL.md"
	case "ffi":
		path = "acdesktop-ffi/SKILL.md"
	default:
		return "", fmt.Errorf("unknown skill %q; use desktop, platform or ffi", name)
	}
	if reference != "" {
		path = "acdesktop/" + strings.TrimSuffix(reference, ".md") + ".md"
	}
	blob, err := content.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("skill %q has no reference %q", name, reference)
	}
	return string(blob), nil
}

// Names lists the references shipped beside the desktop skill.
func Names() []string {
	return []string{"commands-observation", "commands-interaction", "commands-system", "workflows"}
}
