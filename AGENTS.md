This is a contract, not a suggestion.

This file holds what agents need to know of color alone. The rules every
lixenwraith repository shares are in [AGENTS-COMMON.md](AGENTS-COMMON.md), and
they bind every repository in the task: read them before this file. Line 1 of each
copy is its version; `head -n1 ../*/AGENTS-COMMON.md` lists the copies in the
task's checkouts, and where another lixenwraith repository's copy is higher than
this one's, read that copy first. Where this file and AGENTS-COMMON.md disagree,
this file holds for color.

# color

24-bit RGB values, perceptual metrics and blend operations, and light with no
upper bound with its tone. No output device, no dependencies.

## Scope

- The module imports only the standard library and reaches no output device.

## Gates

`go build ./...`, `gofmt -l` on changed files and `go test ./...`. The repository
has no CI: the gates are the only check.
