package unsupported

import (
	"runtime"

	"github.com/neko233-com/acdesktop/internal/contract"
	"github.com/neko233-com/acdesktop/internal/platform"
	"github.com/neko233-com/acdesktop/internal/tree"
)

type Adapter struct{}

func New() platform.Adapter { return &Adapter{} }

func (a *Adapter) Name() string { return runtime.GOOS }

func (a *Adapter) Status() map[string]any {
	return map[string]any{
		"platform":           runtime.GOOS,
		"accessibility":      false,
		"supported_surfaces": []string{},
		"reason":             "this build has no accessibility adapter for " + runtime.GOOS,
	}
}

func (a *Adapter) Apps() ([]platform.App, error) { return nil, notSupported() }

func (a *Adapter) Windows() ([]platform.WindowInfo, error) { return nil, notSupported() }

func (a *Adapter) ResolveWindow(string, int, uint64) (*platform.WindowInfo, *contract.Error) {
	return nil, notSupported()
}

func (a *Adapter) Observe(uint64, platform.ObserveOptions) (*tree.Node, bool, error) {
	return nil, false, notSupported()
}

func (a *Adapter) Act(*tree.Node, platform.Action) (contract.Disposition, *contract.Error) {
	return contract.Safe(), notSupported()
}

func (a *Adapter) Read(*tree.Node, []string) (map[string]any, *contract.Error) {
	return nil, notSupported()
}

func (a *Adapter) Close() {}

func (a *Adapter) Release(*tree.Node) {}

func notSupported() *contract.Error {
	err := contract.NewError(contract.CodePlatformNotSupport,
		"desktop accessibility control is implemented for Windows in this build; "+runtime.GOOS+" has no adapter yet", nil)
	err.Details = map[string]any{"retryable": false}
	return err
}
