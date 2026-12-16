---
paths:
  - "engine/**/*.go"
---

Check the formatting of Go files here with the gofmt of Go 1.21, which is what CI runs: from `engine/`, `$(ls -d ~/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.21.13*/bin/gofmt | head -1) -l .`. A newer gofmt aligns some map literals differently, so `gofmt -w` from the local Go can turn CI red (procedural-memory-14).
