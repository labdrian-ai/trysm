---
paths:
  - "engine/**/*.go"
  - "tui/**/*.go"
  - "archguard/**/*.go"
  - "identity/**/*.go"
  - "telemetry/**/*.go"
---

Check the formatting of Go files in `engine/` with the gofmt of Go 1.21, which is what CI runs: from `engine/`, `set -- ~/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.21.13*/bin/gofmt && "$1" -l .` (a glob and no `ls`, which a user's hook may forbid). A newer gofmt aligns some map literals differently, so `gofmt -w` from the local Go can turn CI red (procedural-memory-14).

Run staticcheck with Go 1.26.1, because it panics under Go 1.27: from the repository root, `GOTOOLCHAIN=go1.26.1 go build -C tools/lint -o <scratch>/staticcheck honnef.co/go/tools/cmd/staticcheck`, then from the module `GOTOOLCHAIN=go1.26.1 <scratch>/staticcheck ./...` (in `tui`, with `-tags backend`) (audit-2026-12-16-8).
