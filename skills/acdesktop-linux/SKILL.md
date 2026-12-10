---
name: acdesktop-linux
tags: linux-automation, accessibility, at-spi, ai-agent, gui-automation, cli
requirements:
  - acdesktop
description: >
  Linux status for the acdesktop CLI. The Linux adapter is not shipped yet: every command
  answers PLATFORM_NOT_SUPPORTED. Use this to know what a Linux caller sees today and what
  the AT-SPI adapter must provide before this skill becomes a usage guide.
---

# acdesktop on Linux

**Not implemented yet.** The Linux build compiles and runs, but the platform adapter is a stub:
`status` reports `platform: unsupported`, and every observation, action, capture and clipboard call
answers `PLATFORM_NOT_SUPPORTED` with `retryable: false`.

This is a deliberate refusal. Do not retry, do not substitute `xdotool` or `ydotool`, and do not
report a desktop state you did not observe.

## What a Linux caller sees

```
$ acdesktop status
{"version":"2.6","ok":true,"command":"status","data":{"platform":"unsupported", ...}}
```

## What the AT-SPI adapter must bring

- A pure-Go D-Bus client speaking AT-SPI over the session bus, so `CGO_ENABLED=0` still holds.
- Bus discovery and the toolkit bridge: a session without `org.a11y.Bus` exposes no tree at all.
- Window enumeration through `org.a11y.atspi.Registry`, not X11 introspection, so Wayland works.
- Element identity over AT-SPI object paths, with the same uniqueness rule the other platforms use
  when a path is not stable.
- Capture through the optional capability interfaces: X11 through XShm, Wayland through the portal
  screenshot API, which requires a user confirmation dialog.

Until then, treat Linux as out of scope and say so plainly.
