# Interaction commands

Every action takes a snapshot-qualified ref and re-identifies the element before it acts. The
result carries `data.disposition`.

## click

```
acdesktop click '@s8f3k2p9:e12'
acdesktop click '@s8f3k2p9:e12' --headed     # physical click at the element's centre
```

Semantic order: Invoke pattern, then Toggle for a checkbox, then SelectionItem for radio buttons,
tabs, list items and data items. When none exists the command fails with `ACTION_NOT_SUPPORTED` and
suggests `--headed`; it does not silently synthesize input.

## toggle

`acdesktop toggle '<ref>'` uses the Toggle pattern and reads the new state back, so success is
`delivered_verified`. Toggling twice returns the original state.

## select

`acdesktop select '<ref>'` uses SelectionItem. It fails with `ACTION_NOT_SUPPORTED` when the element
does not offer that pattern; clicking a tab and selecting a tab are the same operation on Windows.

## set-value and type

```
acdesktop set-value '@s8f3k2p9:e7' --text "hello"
acdesktop type '@s8f3k2p9:e7' --text "hello" --headed
```

`set-value` writes through the Value pattern and reads it back: `delivered_verified`. Elements
without a Value pattern fail with `ACTION_NOT_SUPPORTED`.

`type` tries `set-value` first. With `--headed` it falls back to physical typing into the focused
element; that path is `delivered_unverified` because application-side validation may rewrite the
text. Re-read with `get --field value` to confirm.

## focus and scroll

`focus` moves keyboard focus through the accessibility SetFocus call. `scroll` asks the element's
ScrollItem pattern to bring it into view; it does not synthesize wheel input.

## Disposition

| Value | Meaning | Retry |
|---|---|---|
| `delivered_verified` | the effect was read back | unsafe |
| `delivered_unverified` | dispatch completed, no readback | unsafe |
| `delivery_uncertain` | the call failed after being sent | unsafe |
| `not_delivered` | nothing was sent, or the state was already as asked | safe |

## Common action errors

- `STALE_REF` / `saved_ref_absent`: the UI changed. Snapshot again and use the new ref.
- `AMBIGUOUS_TARGET` / `saved_ref_ambiguous`: an identical twin appeared. Act on something unique.
- `AMBIGUOUS_TARGET` / `identity_not_unique`: the ref was never provably unique. Re-snapshotting
  will not fix it; pick a control that is unique in the window.
- `ACTION_NOT_SUPPORTED`: no accessibility path. Only use `--headed` if a person allows physical
  input, and never to paper over a headless failure.
- `APP_UNRESPONSIVE` / `TIMEOUT`: the app did not answer. Wait for it with `wait` before retrying.
