---
name: acdesktop-windows
tags: windows-automation, accessibility, uia, ai-agent, gui-automation, cli
requirements:
  - acdesktop
description: >
  Windows platform guide for the acdesktop CLI: what works on Windows today, the measured
  UI Automation behavior an agent must know (empty WinUI trees, ref identity on twins,
  headed-only physical input), PowerShell quoting, elevation limits, and troubleshooting.
  Triggers on: "windows desktop automation", "UIA tree", "automate Windows app",
  "acdesktop on Windows", "elevated window input blocked", or any Windows GUI task.
---

# acdesktop-windows

This file covers only what differs on Windows. The loop, refs, envelope and sessions are in the
desktop skill.

Requirements: Windows 10 1809+ or Windows 11, x64 or ARM64 (x86 only under WoW64). Run it inside the
signed-in user's interactive session. Session 0 (services), Server Core, the secure desktop (UAC
prompt, sign-in), a locked desktop and another user's session are not supported: observation returns
little or nothing there.

## Capability table

| Group | Commands | State on Windows |
|---|---|---|
| Observation | `status`, `apps`, `windows`, `snapshot`, `find`, `get` | Works. UI Automation over raw COM |
| Ref interaction | `click`, `toggle`, `select`, `focus`, `scroll`, `set-value`, `type` | Works, semantic by default; `type --headed` synthesizes keys |
| Waiting | `wait` | Works: window exists, `--gone`, or an element by `--role` / `--containing` |
| Capture | `screenshot` | Works: PrintWindow with a screen-copy fallback |
| Clipboard | `clipboard get` / `clipboard set` | Works, text only |
| Batching | `batch` | Works |
| Apps | `launch`, `close-app` | Works: CreateProcess pid; close sends WM_CLOSE and reports whether the process exited |
| Windows | `focus-window`, `move-window`, `resize-window`, `minimize`, `maximize`, `restore`, `close-window` | Works headless, no simulated input |
| Sessions and skills | `session`, `skills` | Works |

Not shipped yet: raw mouse and keyboard synthesis, drag, notifications, UAC-elevated windows, MCP.
Asking for one of those is an unknown command, not a degraded success.

## PowerShell

- Quote every ref: `acdesktop click '@abc12345:e4'`. A bare `@token` is the splatting operator.
- `$env:ACDESKTOP_SESSION = 'abc123'` instead of `export`.
- Parse with `| ConvertFrom-Json`, not `jq`.
- Paths with spaces need quotes: `--out 'C:\Users\me\My Documents\shot.png'`.

## First contact

1. `acdesktop status`. `accessibility: true` is the gate; if it is false, read
   `accessibility_error` before trying anything else.
2. `acdesktop windows` to see what is on screen. The list is filtered to real application windows.
3. `acdesktop snapshot --app <exe>` with the executable name without `.exe`.

## Measured behavior you must respect

- **Empty trees are real.** Windows 11 Notepad (WinUI 3) exposes no child elements under UI
  Automation. `snapshot` returns a window node with no children and `complete: true`. That is the
  truth of the platform; do not retry with another shape or blame the tool.
- **Twins have no ref.** Ref identity is role + automation id + name, counted over one complete read
  of the window. Two identical buttons in a list are indistinguishable; both candidates are refused
  with `identity_not_unique`. Aggregators must act on a control that is unique in the window.
- **Minimized windows expose almost nothing.** Restore the window first; observation cannot
  synthesize the restore.
- **Chromium and Electron** expose a large virtualized tree: use `--skeleton`, then `--root`. Rows
  appear only after they are realized.
- **Some windows refuse to paint.** `screenshot` first asks the window to render itself; when that
  yields nothing it copies the screen region, which needs the window visible and not covered.
- **Elevated windows (UIPI).** A non-elevated process cannot read or drive an elevated one:
  observation comes back empty and actions fail. Do not work around it by launching elevated
  processes; report it.
- **UIA calls are serialized** inside one process. A stuck app blocks every command in that process,
  which is why `wait` exists and why observations take `--timeout-ms`.

## Troubleshooting

| Symptom | Cause | Move |
|---|---|---|
| `accessibility: false` | COM could not create the automation client | Report `accessibility_error`; do not loop |
| `WINDOW_NOT_FOUND` | no visible window matches `--app` | `windows` and use the exact executable name or `--pid` |
| Empty tree on a modern app | WinUI 3 exposes no children | Say so; the app is not automatable through UIA today |
| `STALE_REF` right after a snapshot | the app re-rendered between read and act | snapshot again and act within one observation |
| `AMBIGUOUS_TARGET` / `identity_not_unique` | identical twins | act on a unique control instead |
| `TIMEOUT` on `wait` | the condition never held inside your window | widen `--timeout-ms` once, then investigate the app |
| Actions do nothing but `ok: true` | you trusted the envelope | re-read with `get` or a fresh `snapshot` |

## Verification

Always confirm by observation: `get` the field you wrote, `snapshot` the region you clicked, or
`windows` the window you closed. A `delivered_unverified` disposition means exactly that: dispatched,
not confirmed.
