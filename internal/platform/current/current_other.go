//go:build !windows

package current

import (
	"github.com/neko233-com/acdesktop/internal/platform"
	"github.com/neko233-com/acdesktop/internal/platform/unsupported"
)

func New() (platform.Adapter, error) { return unsupported.New(), nil }
