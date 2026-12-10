---
name: acdesktop-macos
tags: macos-automation, accessibility, ax, ai-agent, gui-automation, cli
requirements:
  - acdesktop
description: >
  macOS status for the acdesktop CLI. The macOS adapter is not shipped yet: every command
  answers PLATFORM_NOT_SUPPORTED. Use this to know what a macOS caller sees today and what
  the AX adapter must provide before this skill becomes a usage guide.
---

# acdesktop on macOS

**Not implemented yet.** The macOS build compiles and runs, but the platform adapter is a stub:
`status` reports `platform: unsupported`, and every observation, action, capture and clipboard call
answers `PLATFORM_NOT_SUPPORTED` with `retryable: false`.

That is a deliberate refusal, not a degraded result. Do not retry, do not fall back to AppleScript,
and do not report a desktop state you did not observe.

## What a macOS caller sees

```
$ acdesktop status
{"version":"2.6","ok":true,"command":"status","data":{"platform":"unsupported", ...}}

$ acdesktop snapshot --app Finder
{"version":"2.6","ok":false,"command":"snapshot","error":{"code":"PLATFORM_NOT_SUPPORTED", ...}}
```

## What the AX adapter must bring

- Accessibility (AX) element reads over purego, so `CGO_ENABLED=0` still holds.
- `permissions` reporting for the Accessibility and Screen Recording grants, with a guided
  System Settings path, since AX returns empty trees when the launching app is not trusted.
- Element identity: macOS reuses `AXUIElementRef` pointers across sibling branches, so traversal
  needs an ancestor-path guard and refs must carry the element's own address to resolve twins.
- Menu bar, sheet, popover and alert surfaces, which are application-owned rather than window-owned.
- Capture and clipboard through the same optional capability interfaces Windows implements.

Until then, treat macOS as out of scope and say so plainly.
