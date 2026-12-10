# AGENTS.md

Guidance for AI coding agents working in this repository.

acdesktop is a tool that AI agents invoke, not an agent. It is a Go CLI plus a MyGo native GUI that reads
native accessibility trees and returns structured JSON with ref-based element ids. The observe-act loop lives
in the calling agent. It never embeds an LLM; the GUI is a human inspector, not a second agent.

## Non-negotiables

- **CGO stays off.** `CGO_ENABLED=0` in every build, test and CI lane. Windows UIA is reached through raw COM
  vtable calls on `golang.org/x/sys/windows`; adding a cgo binding is a design change, not a fix.
- **Fixes must be application-agnostic.** Never branch on app names, exe names, window titles or a known app's
  UI layout. Work through the shared accessibility contract: roles, automation ids, stable names, ownership.
  Names belong in tests and examples, never in runtime special cases.
- **One envelope per invocation.** Every command prints exactly one JSON envelope on stdout; errors carry a
  code, a message and a disposition. Exit codes: 0 success, 1 structured error, 2 argument error.
- **Refs are snapshot-qualified.** `@<snapshot_id>:e<N>` is the only accepted form; a bare `@e1` is
  `INVALID_ARGS`. A ref resolves only when one complete read of its window proved it unique at capture and
  exactly one live element still matches role + native_id + name.
- **Node handles never escape.** `tree.Node.Handle` is a raw COM pointer with `json:"-"`. It is valid only
  until `Adapter.Release` runs, so commands must `defer ctx.Adapter.Release(root)`.
- **Optional capabilities answer, never guess.** Capture and clipboard live behind `platform.Capturer` and
  `platform.Clipboard`. An adapter that cannot do the work must not implement them: the command then answers
  `PLATFORM_NOT_SUPPORTED` instead of an empty string or a blank image.
- **Skills describe shipped behavior.** `skills/` compiles into the binary and is the agent-facing contract. A
  command that does not exist must not appear in a skill; a skill that lies is the same defect as a broken
  command.

## Commands

```powershell
go build -trimpath -ldflags "-s -w" -o build/acdesktop.exe .   # CLI + GUI, one binary
go test ./...                                                   # unit tests, no window needed
go tool mygo vet                                                # go vet + native UI lifetime rules
go tool mygo dev                                                # hot reload the GUI
go tool mygo build                                              # installer / package into build/
task check                                                      # fmt:check + vet + test
```

`go test ./...` covers the CLI contract, ref storage and resolution, snapshot presentation, and the GUI view
through `ui.NewTester` (no window). Anything touching a real UI is verified by driving the built binary
against live apps, not by unit tests.

## Where things live

```
main.go                        dispatch: `gui` subcommand, else the CLI
internal/contract/             envelope, error codes, dispositions, exit codes
internal/args/                 flag parser; unknown flags are refused, not ignored
internal/state/                state root (ACDESKTOP_HOME or ~/.acdesktop), sessions, snapshot pruning
internal/tree/                 Node, roles, interactive role table, walking
internal/refs/                 snapshot ids, refmap store, identity resolution
internal/platform/             Adapter interface and shared platform types
internal/platform/windows/     UI Automation over raw COM, window enumeration, SendInput, GDI capture, clipboard
internal/commands/             one file per command family; Capture owns ref assignment
internal/cli/                  command table, global flags, help, batch dispatch
internal/gui/                  MyGo native views: window list, tree list, detail panel
skills/                        agent-facing skills, embedded into the binary
```

`internal/platform/windows` is the only adapter with behavior today. The `unsupported` adapter answers
`PLATFORM_NOT_SUPPORTED`, which is the correct answer until a real macOS (AX) or Linux (AT-SPI) adapter exists.

`apps/docs/` is the previous product's documentation site (Next.js + fumadocs, deployed from Vercel). It has not
been rebuilt for this surface; treat its pages as stale until that work lands, and never cite it as truth about
the current commands.

## Adding a command

1. Implement it in `internal/commands/` returning a `contract.Envelope`.
2. Register it in `handlers` in `internal/cli/cli.go` and add its flags to `internal/args/args.go`.
3. Add its line to the usage text, and a unit test that fails on the wrong envelope or exit code.
4. Update the matching skill in `skills/acdesktop/`; skills compile into the binary.

## Windows UI Automation, as measured

UIA objects are COM; `comCall(obj, slot, args...)` calls a vtable slot, with `this` first and slots 0-2 being
IUnknown. The slots below were verified against live apps on Windows 11, and getting one wrong quietly returns
a different object instead of failing:

| Interface | Slot | Method |
|---|---|---|
| IUIAutomation | 5 / 6 / 14 | GetRootElement / ElementFromHandle / get_RawViewWalker |
| IUIAutomationTreeWalker | 4 / 6 | GetFirstChildElement / GetNextSiblingElement |
| IUIAutomationElement | 3 / 16 / 21 / 23 / 28 / 43 | SetFocus / GetCurrentPattern / ControlType / Name / IsEnabled / BoundingRectangle |

- `CLSID_CUIAutomation8` (`E22AD333-…`) is what Windows 8+ registers; `CLSID_CUIAutomation` is absent on a
  clean Windows 11 install, so it is tried second.
- The client is created in a multithreaded apartment and every call is serialized under `automationMu`.
- Read strings with the direct getters (`get_CurrentName`, …) instead of `GetCurrentPropertyValue`, which
  returns a VARIANT and buys nothing here.
- A window can expose no child elements at all (WinUI 3 apps such as Windows 11 Notepad). That is a real empty
  tree, not a traversal bug: report it, do not retry differently.

## Testing and verification

- `go test ./...` and `go tool mygo vet` must be green before claiming work is done.
- Verify a platform change by observing the effect (`snapshot`, `get`), never by trusting `ok: true`.
- A ref action is `delivered_verified` only with a readback, `delivered_unverified` after a completed dispatch,
  and `not_delivered` only when nothing was sent; only `not_delivered` is safe to retry.
- Keep the release binary under 40 MB; CI fails above it.
