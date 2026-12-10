package commands

import (
	"fmt"
	"strings"
	"time"

	"github.com/neko233-com/acdesktop/internal/args"
	"github.com/neko233-com/acdesktop/internal/contract"
	"github.com/neko233-com/acdesktop/internal/platform"
	"github.com/neko233-com/acdesktop/internal/tree"
)

const (
	waitInterval  = 150 * time.Millisecond
	waitMinBudget = 300 * time.Millisecond
)

// WaitCommand polls until a condition holds or the deadline passes. It exists so
// a caller never has to sleep and hope: the observable condition is the wake-up.
func WaitCommand(ctx *Context, f *args.Flags) contract.Envelope {
	timeout := ctx.timeout(f.Int("timeout-ms", 0))
	if timeout < waitMinBudget {
		timeout = waitMinBudget
	}
	deadline := time.Now().Add(timeout)
	wantGone := f.Bool("gone")
	wantText := f.Str("containing")
	wantRole := strings.ToLower(f.Str("role"))
	polled := 0

	for {
		polled++
		satisfied, win, detail, pollErr := waitOnce(ctx, f, wantGone, wantText, wantRole)
		if satisfied {
			data := map[string]any{"satisfied": true, "polls": polled, "elapsed_ms": elapsedSince(deadline, timeout)}
			if win != nil {
				for key, value := range windowData(win) {
					data[key] = value
				}
			}
			for key, value := range detail {
				data[key] = value
			}
			return contract.Success("wait", data)
		}
		if pollErr != nil && pollErr.Code != contract.CodeWindowNotFound && pollErr.Code != contract.CodeAppNotFound {
			return contract.Failure("wait", pollErr)
		}
		if time.Now().After(deadline) {
			return contract.Failure("wait", waitTimeout(f, wantGone, wantText, timeout, polled))
		}
		sleep := waitInterval
		if remaining := time.Until(deadline); remaining < sleep {
			sleep = remaining
		}
		time.Sleep(sleep)
	}
}

func waitOnce(ctx *Context, f *args.Flags, wantGone bool, wantText, wantRole string) (bool, *platform.WindowInfo, map[string]any, *contract.Error) {
	win, winErr := targetWindow(ctx, f)
	if wantGone {
		if winErr != nil {
			return true, nil, map[string]any{"gone": true}, nil
		}
		return false, win, nil, nil
	}
	if winErr != nil {
		return false, nil, nil, winErr
	}
	if wantText == "" && wantRole == "" {
		return true, win, map[string]any{"condition": "window_exists"}, nil
	}
	root, complete, observeErr := observeWindow(ctx, win, 0, defaultBudget, ctx.timeout(f.Int("timeout-ms", 0)))
	if observeErr != nil {
		return false, win, nil, observeErr
	}
	defer ctx.Adapter.Release(root)
	matched := countMatching(root, wantRole, wantText)
	if matched == 0 {
		return false, win, nil, nil
	}
	return true, win, map[string]any{"condition": "element_present", "matched": matched, "complete": complete}, nil
}

func countMatching(root *tree.Node, role, containing string) int {
	matched := 0
	lowered := strings.ToLower(containing)
	tree.Walk(root, func(n *tree.Node) bool {
		if role != "" && n.Role != role {
			return true
		}
		if lowered != "" && !strings.Contains(strings.ToLower(n.Name), lowered) {
			return true
		}
		matched++
		return matched < 64
	})
	return matched
}

func waitTimeout(f *args.Flags, wantGone bool, wantText string, timeout time.Duration, polls int) *contract.Error {
	subject := f.Str("app")
	if subject == "" && f.Int("pid", 0) != 0 {
		subject = fmt.Sprintf("pid %d", f.Int("pid", 0))
	}
	if subject == "" {
		subject = f.Str("window")
	}
	condition := "a window for " + subject
	if wantGone {
		condition = "no window for " + subject
	}
	if wantText != "" {
		condition += fmt.Sprintf(" containing %q", wantText)
	}
	mapped := contract.NewError(contract.CodeTimeout,
		fmt.Sprintf("waited %s for %s", timeout, condition),
		map[string]any{"polls": polls, "retryable": false})
	mapped.Recovery = &contract.Recovery{Strategy: "poll_again", Retryable: false}
	return mapped
}

func elapsedSince(deadline time.Time, timeout time.Duration) int64 {
	remaining := time.Until(deadline)
	if remaining < 0 {
		remaining = 0
	}
	return int64((timeout - remaining) / time.Millisecond)
}
