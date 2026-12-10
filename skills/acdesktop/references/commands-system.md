# System commands

## wait

Poll a condition instead of sleeping.

```
acdesktop wait --app "Chrome" --timeout-ms 8000                      # a window exists
acdesktop wait --app "Chrome" --gone --timeout-ms 8000               # it closed
acdesktop wait --app "Chrome" --containing "Downloads" --timeout-ms 5000
acdesktop wait --pid 4123 --role dialog --timeout-ms 5000
```

`data` carries `satisfied: true`, `polls`, `elapsed_ms`, the window fields, and `condition`
(`window_exists` or `element_present`, with `matched`). Polling runs every 150 ms.

`--timeout-ms` defaults to 5000. On expiry the command answers `TIMEOUT` with
`recovery: {strategy: poll_again, retryable: false}` and the number of polls: the condition did not
hold inside the window you allowed, so widen it deliberately rather than retrying blindly.

`wait --gone` succeeds when no window matches, including before the app ever started.

## screenshot

```
acdesktop screenshot --app "WindowsTerminal"
acdesktop screenshot --app "Explorer" --out .\shot.png
```

Writes one PNG and reports `path`, `bytes`, `bounds`, `format` and the window identity. Without
`--out` it writes `<state root>/captures/<app>-<hwnd>.png`. Capture asks the window to paint itself
(PrintWindow), so a covered window still captures; a window that refuses falls back to a screen copy
of that region, which requires it to be visible.

Platforms without capture answer `PLATFORM_NOT_SUPPORTED` rather than writing a blank image.

## clipboard

```
acdesktop clipboard get
acdesktop clipboard set --text "pasted value"
```

Text only (CF_UNICODETEXT on Windows). `get` on an empty clipboard returns `text: ""` and
`length: 0`, which is a successful read. `set --text ""` clears it. Opening the clipboard is
retried for about 300 ms because other applications hold it briefly; a permanent failure is
`ACTION_FAILED` with `retryable: true`.

Use the clipboard only when the user's intent allows it: it is a shared, visible surface and it
overwrites whatever the person had copied.

## batch

```
acdesktop batch --file plan.json
'[{"command":"status"},{"command":"snapshot","app":"Notepad","interactive":true}]' | acdesktop batch
```

Input is a JSON array of commands, or `{"commands": [...]}`. Each entry has `command`, optional
`args` (positional values) and any other key treated as a flag:

```json
[
  {"command": "snapshot", "app": "Notepad", "interactive": true, "compact": true},
  {"command": "click", "args": ["@abc12345:e4"]},
  {"command": "get", "ref": "@abc12345:e4", "field": "value"}
]
```

- Entries run in order in one process, sharing the adapter and the session namespace.
- Each entry's envelope appears in `data.results` in input order, with its own `ok`.
- `data.count` and `data.failed` summarise the run. Any failure makes the batch envelope `ok: false`
  with `ACTION_FAILED`, and every result is still present.
- `batch` and `gui` cannot nest.
- An unknown flag inside an entry fails that entry as `INVALID_ARGS`; flags are never silently
  dropped.

Batch exists to save process startups and to keep one observation context. It does not change
semantics: an action retried inside a batch is as unsafe as one retried outside it.

## session

`session start [--desc "..."]` creates an isolated ref namespace and returns `session_id`. Pass it
to later commands as `--session <id>`; starting a session does not activate it for new processes.
`session end <id>`, `session list`, `session status` manage the rest. Without `--session` and
without `ACDESKTOP_SESSION`, refs live in the `default` namespace.

## skills

`skills get desktop [reference]` prints this skill or one of its references.
`skills get windows`, `skills get macos` and `skills get linux` print the platform skill.

## Exit codes

`0` success, `1` structured error, `2` argument or parse error. The envelope is always on stdout,
one line, compact JSON.
