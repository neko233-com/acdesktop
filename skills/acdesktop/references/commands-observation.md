# Observation commands

## status

Reports the platform, whether the accessibility API actually initialized, the `supported_surfaces`
list, the state root, and the active session namespace. `accessibility: false` carries
`accessibility_error`. On Windows this is the first call to make: it is the cheapest proof that
UI Automation is reachable.

## apps and windows

`apps` groups visible top-level windows by process and executable. `windows` lists every visible
top-level window with `title`, `app`, `pid`, `hwnd`, `bounds` and `focused`.

Both drop shell and infrastructure windows: invisible windows, windows with no drawable area, tool
windows (`WS_EX_TOOLWINDOW`), no-activate windows, and owned windows that are not the app's main
window. If a window you expect is missing, it was filtered on one of those grounds.

## snapshot

One complete read of one window.

```
acdesktop snapshot --app "WindowsTerminal"            # full tree
acdesktop snapshot --app "WindowsTerminal" -i --compact
acdesktop snapshot --root '@s8f3k2p9:e3' -i --compact # drill into one region
```

| Flag | Effect |
|---|---|
| `--app` / `--pid` / `--hwnd` | pick the window; `--app` matches the executable without `.exe` |
| `-i`, `--interactive` | keep only nodes that can be acted on |
| `--skeleton` | keep the first two levels, cut deeper branches with `children_count` |
| `--depth N` | stop at depth N |
| `--compact` | omit bounds from every node |
| `--root <ref>` | read only that subtree, merging its refs into the same snapshot id |
| `--timeout-ms N` | observation deadline |

`data` carries `snapshot_id`, `ref_count`, `complete` and `tree`. A read that hits the budget still
succeeds with `complete: false` and `truncated: true`; every cut node carries `subtree_truncated`.
A `--root` read that runs out of budget fails with `TIMEOUT` instead of returning a partial subtree.

A window may expose no children at all. Windows 11 Notepad (WinUI 3) does exactly that: an empty
tree is the truth, not a traversal bug. Report it; do not retry with a different shape.

## find

```
acdesktop find --app "WindowsTerminal" --role button --limit 5
acdesktop find --app "Notepad" --containing "save"
```

Filters by `--role` (lowercase role name), `--name` (exact) and `--containing` (case-insensitive
substring). `--limit` defaults to 20. Matches carry refs valid in the new snapshot id and the refmap
is saved, so acting on a match works immediately. No match is `ELEMENT_NOT_FOUND`, `retryable: true`.

## get

```
acdesktop get '@s8f3k2p9:e1'
acdesktop get '@s8f3k2p9:e1' --field role,value,bounds
```

Reads live field values for one element: `role`, `name`, `native_id`, `class`, `description`,
`value`, `enabled`, `focused`, `offscreen`, `bounds`, `pid`. Without `--field` it reads the default
set. `get` re-identifies the ref first, so `STALE_REF` and `AMBIGUOUS_TARGET` are possible.

Use `get` to verify what an action changed; never trust `ok: true` alone.

## Reading a large window

1. `snapshot --skeleton --compact` to see the shape and each cut branch's `children_count`.
2. Pick the branch that owns the target and `snapshot --root <ref>` it.
3. `find` inside that drilled region for the control you want.

Every drill keeps the snapshot id, so refs taken before the drill stay usable outside the subtree.
