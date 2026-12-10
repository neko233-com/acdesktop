# Workflows

Each pattern below is a working sequence, not a suggestion. Verify by reading state back; `ok: true`
alone proves nothing.

## Fill a form

```
acdesktop find --app "Notepad" --role edit
acdesktop set-value '@abc12345:e3' --text "first field"
acdesktop get '@abc12345:e3' --field value     # must equal what you wrote
```

If `set-value` answers `ACTION_NOT_SUPPORTED`, the element has no Value pattern: use
`type ... --headed` only with permission, then re-read the value.

## Press a dialog button

```
acdesktop snapshot --skeleton --app "App"
acdesktop snapshot --root '@abc12345:e20' -i       # the dialog subtree
acdesktop click '@abc12345:e24'
acdesktop wait --app "App" --gone --timeout-ms 4000  # the dialog closed
```

A modal dialog usually appears as a new window, not as a child of the window that opened it. After a
click that opens one, run `windows` again and pick the new window instead of drilling the old tree.

## Wait for work to finish

```
acdesktop click '@abc12345:e5'
acdesktop wait --app "App" --containing "Done" --timeout-ms 15000
```

Never `Start-Sleep` and then check. A sleep cannot tell you whether the work finished or whether it
finished early.

## Scroll to find a row

```
acdesktop find --app "App" --containing "Invoice 2024-11"
# not found: ELEMENT_NOT_FOUND
acdesktop snapshot --app "App" -i --compact
acdesktop scroll '@abc12345:e30'          # bring the list region into view
acdesktop find --app "App" --containing "Invoice 2024-11"
```

Virtualized lists only expose the rows currently realized. If a row is missing, scroll the container
and re-read; do not conclude the data is absent.

## Read a whole dense window

```
acdesktop snapshot --app "App" --skeleton --compact     # shape and children_count
acdesktop snapshot --root '@abc12345:e7' --skeleton      # one branch at a time
acdesktop find --app "App" --role button --limit 10      # what is actionable in that branch
```

Keep the snapshot id from the first call; drills add to it.

## Capture evidence

```
acdesktop screenshot --app "App" --out .\evidence\after.png
acdesktop clipboard get                                  # only if the task needs the clipboard
```

Report the absolute `path` you got back. Do not guess a path you did not ask for.

## Batch a check-then-act sequence

```json
[
  {"command": "wait", "app": "App", "timeout-ms": 8000},
  {"command": "snapshot", "app": "App", "interactive": true, "compact": true},
  {"command": "find", "app": "App", "role": "button", "name": "Save"}
]
```

Read `data.results` entry by entry. A `failed` count above zero means at least one step did not
happen, and later entries ran anyway: check each one before assuming a state.

## Anti-patterns

- Sleeping instead of `wait`.
- Re-snapshotting identical twins to "fix" `AMBIGUOUS_TARGET`.
- Switching to `--headed` after an `ACTION_NOT_SUPPORTED` without permission.
- Trusting `ok: true` from `click` as proof the effect landed.
- Reusing a ref after the UI changed.
- Building a bare `@e1`; refs are always `@<snapshot>:e<N>`.
- Retrying an action whose disposition is not `not_delivered`.
- Treating an empty tree from a WinUI 3 window as a bug and retrying it in another shape.
