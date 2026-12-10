// Package skills embeds the agent-facing skills so the binary can print them.
package skills

import (
	"embed"
	"fmt"
	"runtime"
	"strings"
)

//go:embed acdesktop acdesktop-windows acdesktop-macos acdesktop-linux
var content embed.FS

// Get returns the skill text for a name: desktop, platform (the running OS), a
// platform name, or a reference file inside the desktop skill.
func Get(name string, reference string) (string, error) {
	if reference != "" && (name == "" || strings.EqualFold(name, "desktop")) {
		path := "acdesktop/references/" + strings.TrimSuffix(reference, ".md") + ".md"
		blob, err := content.ReadFile(path)
		if err != nil {
			return "", fmt.Errorf("desktop skill has no reference %q; try one of %v", reference, Names())
		}
		return string(blob), nil
	}
	path, err := skillPath(name)
	if err != nil {
		return "", err
	}
	blob, err := content.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("skill %q is not bundled", name)
	}
	return string(blob), nil
}

func skillPath(name string) (string, error) {
	switch strings.ToLower(name) {
	case "", "desktop":
		return "acdesktop/SKILL.md", nil
	case "platform":
		return platformSkill(runtime.GOOS), nil
	case "windows":
		return "acdesktop-windows/SKILL.md", nil
	case "macos":
		return "acdesktop-macos/SKILL.md", nil
	case "linux":
		return "acdesktop-linux/SKILL.md", nil
	default:
		return "", fmt.Errorf("unknown skill %q; use desktop, platform, windows, macos or linux", name)
	}
}

func platformSkill(goos string) string {
	switch goos {
	case "windows":
		return "acdesktop-windows/SKILL.md"
	case "darwin":
		return "acdesktop-macos/SKILL.md"
	default:
		return "acdesktop-linux/SKILL.md"
	}
}

// Names lists the references shipped beside the desktop skill.
func Names() []string {
	return []string{"commands-observation", "commands-interaction", "commands-system", "workflows"}
}
