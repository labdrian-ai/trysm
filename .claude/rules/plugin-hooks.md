---
paths:
  - "engine/settings/plugin_hooks.go"
  - "plugins/trysm/hooks/**"
  - "plugins/trysm-codex/hooks/**"
  - "engine/plugingen/**/*.sh"
---

A plugin hook command that calls a program a machine may not have, such as `timeout`, checks that it runs before using it, and its test runs the command with a `PATH` without it (builder-guard-fail-closed-5).

In a hook or a script the plugin ships (trysm-codex, U3b and U5b):

- busybox awk reads `\/` inside a bracket expression of a regex literal as two characters: put a whitelist in a string, and run it under gawk, mawk and busybox.
- `field` of `lib.sh` gives an empty text with status 0 for a missing key: a hook that has to block when it cannot read its input requires a text that is not empty.
- A helper called inside `$(...)` cannot stop a POSIX script, and a pipeline gives only its last status: use a function that sets a variable.
- A failing `cat` or `mv` that a test puts on the `PATH` is not reached under busybox `sh`, which runs its own.
