# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

All tasks run via `mise run <task>`. The toolchain (Go 1.27.5, golangci-lint 2.16.0) is pinned in `mise.toml`. govulncheck is a Go tool dependency in `go.mod`, run with `go tool govulncheck`.

| Task | Command |
|---|---|
| Build `bin/mosaic` | `mise run build` |
| Format | `mise run fmt` |
| Lint | `mise run lint` |
| Run tests (race detector) | `mise run test` |
| Vulnerability audit | `mise run vuln` |
| All of the above but build | `mise run check` |
| Upgrade dependencies | `mise run deps` |

## Architecture

This is a CLI application — there is no web server. It takes a target image and one or more folders of tile images and generates a photomosaic.

- `cmd/mosaic` — CLI entry point. `run()` parses flags (stdlib `flag`), loads, builds and saves; `main()` only wires signals, logging and the exit code, so `run()` is testable.
- `internal/mosaic` — the algorithm.
  - `LoadTiles` decodes, resizes and averages tile images in parallel (one goroutine per CPU, bounded by a semaphore); bad files are logged and skipped.
  - `Build` downsamples the target to one pixel per grid cell, then fills grid rows in parallel; each row writes a disjoint band of the output, so no locking.
  - `nearest` is a brute-force nearest-colour search, fast enough for thousands of tiles.
- `internal/imageio` — decode (JPEG, PNG, GIF, BMP, TIFF, WebP) and encode by extension (JPEG, PNG, BMP, TIFF); unsupported output formats fall back to PNG.

The only dependency is `golang.org/x/image` (resampling, BMP/TIFF/WebP).

Tests build synthetic images in memory or in `t.TempDir()` — no fixture files.
