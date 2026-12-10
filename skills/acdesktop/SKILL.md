---
name: acdesktop
tags: computer-use, desktop-automation, accessibility, ai-agent, gui-automation, cli
requirements:
  - acdesktop
description: >
  Read and operate desktop applications through the native accessibility tree with the acdesktop CLI.
  Use when an AI agent must see or act on a desktop GUI: read UI state, click buttons, toggle
  checkboxes, select tabs, write values, focus elements, scroll, wait for a window, capture a
  window as PNG, use the text clipboard, or batch several commands in one process.
  Triggers on: "read UI", "click button", "fill form", "snapshot app", "accessibility tree",
  "computer use", "operate desktop", "wait for window", "screenshot app", "acdesktop".
---

# acdesktop

acdesktop reads and operates desktop apps through the OS accessibility tree. Every command prints
exactly one JSON envelope (`ok`, plus `data` or `error`). It is a tool, not an agent: the observe,
act, verify loop runs in you.

Platform support today:

| Platform | State |
|---|---|
| Windows | UI Automation over COM, no cgo. Full command surface below. |
| macOS | `PLATFORM_NOT_SUPPORTED` until the AX adapter lands. |
| Linux | `PLATFORM_NOT_SUPPORTED` until the AT-SPI adapter lands. |

## Shell syntax

Examples use a POSIX shell. In PowerShell quote every ref (`'@s8f3k2p9:e1'`), because a bare
`@token` is the splatting operator. Use `$env:NAME = 'value'` instead of `export`, and
`| ConvertFrom-Json` instead of `jq`.

## First run

1. `acdesktop status` reports the platform, whether accessibility is live, and `supported_surfaces`.
2. `acdesktop skills get platform` loads the skill for the OS the binary runs on.
3. `acdesktop --help` lists the command table. This skill does not repeat every flag.

## The loop

```
acdesktop snapshot --skeleton --app "WindowsTerminal" -i --compact   # shallow map, children_count on cuts
acdesktop snapshot --root '@s8f3k2p9:e3' -i --compact                # drill into one region
acdesktop click '@s8f3k2p9:e12'                                      # act on a qualified ref
acdesktop snapshot --root '@s8f3k2p9:e3' -i --compact                # verify by re-reading the region
```

- A small app needs no skeleton: take a full `snapshot -i`.
- `-i` keeps interactive nodes only, so a row's static label disappears. To learn which row a
  repeated button belongs to, drill that row with `--root` and leave out `-i`.
- A `--root` drill adds refs to the same snapshot id. Refs outside the drilled subtree, and the
  drilled root, stay valid; refs inside it are replaced and an old one returns `STALE_REF`.
- After an async step use `wait`, never a fixed sleep. A sleep is a race.

## Refs

- Refs are snapshot-qualified: `@<snapshot_id>:e<N>`, for example `@s8f3k2p9:e1`. Pass them on
  unchanged. A bare `@e1` is `INVALID_ARGS`.
- Refs live for one snapshot. After any UI change, re-read the affected region or snapshot again.
- Only addressable elements get refs: interactive roles, or elements advertising a primary action.
- Before acting, a command re-identifies the element: the ref resolves only when it was unique in
  its window at capture (role + native id + name, counted over one complete read) and exactly one
  live element still matches.
- `STALE_REF` with `details.kind: saved_ref_absent`: the element is gone. Snapshot again.
- `AMBIGUOUS_TARGET`: `saved_ref_ambiguous` (an identical twin appeared) or
  `identity_not_unique` (the ref was never unique; re-snapshotting twins will not help). Act on a
  control that is unique in the window.
- `SNAPSHOT_NOT_FOUND`: the snapshot id expired. Snapshot again.

## Delivery and retry

Action results carry `data.disposition`; errors carry `error.disposition`. Each has `delivery` and
`retry`.

- Retry only when `disposition.retry` is `safe`, which is the same as `delivery: not_delivered`.
- Anything else may have landed: a repeat can click twice, type twice, or toggle twice.
- On an unsafe disposition read live state (`get`, or a fresh snapshot) before deciding.
- Branch on `error.code` and `error.disposition`, never on message text.
- `details.retryable: false` means more waiting cannot change the outcome.

## Headless and headed

Ref actions are headless: semantic accessibility calls that never take focus, move the cursor,
synthesize keys or touch the clipboard. When no semantic path exists the action fails closed with
`ACTION_NOT_SUPPORTED`. Pass `--headed` only when a person permits physical input; never use it to
recover from a headless failure.

## References

Load one only when you need it: `acdesktop skills get desktop <reference>`.

| Reference | Open it when |
|-----------|--------------|
| `commands-observation` | You need `snapshot`, `find`, `get` semantics, partial trees, or the `--root` rules |
| `commands-interaction` | You choose between click, toggle, select, set-value, type, focus, scroll, or debug an action error |
| `commands-system` | You use `wait`, `screenshot`, `clipboard`, `batch`, `launch`, close-app, window control, sessions, or load skills |
| `workflows` | You want worked patterns (forms, dialogs, waiting for a new window, scroll-find) and anti-patterns |
