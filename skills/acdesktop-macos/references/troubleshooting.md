# macOS troubleshooting

The macOS adapter is not shipped. Every command answers `PLATFORM_NOT_SUPPORTED`, so this file
covers only that answer and the two failures a macOS caller can still hit.

## PLATFORM_NOT_SUPPORTED

**Symptom.** Any observation, action, capture or clipboard command fails with
`PLATFORM_NOT_SUPPORTED` and `retryable: false`.

**Cause.** `build_adapter()` selected the stub adapter because no macOS implementation exists yet.

**Fix.** None on the caller side. Do not retry, do not substitute AppleScript, and do not report
desktop state you did not observe. Report the limitation to the person who asked.

## Binary does not start

**Symptom.** Gatekeeper refuses the binary.

**Cause.** A binary downloaded without a notarized signature.

**Fix.** Build from source (`go build -trimpath -ldflags "-s -w" -o build/acdesktop .`) and run it
from the checkout; the Go toolchain produces an unsigned but locally trusted binary.

## Unknown command

**Symptom.** `INVALID_ARGS` naming an unknown command, together with the current command list.

**Cause.** The command existed in an older Rust build and has not been ported to the Go
implementation.

**Fix.** Use one of the names in `error.details.commands`. The list is the whole surface.
