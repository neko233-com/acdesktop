//go:build windows

package current

import (
	"github.com/neko233-com/acdesktop/internal/platform"
	"github.com/neko233-com/acdesktop/internal/platform/windows"
)

func New() (platform.Adapter, error) { return windows.New(), nil }
