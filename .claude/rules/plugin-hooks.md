---
paths:
  - "engine/settings/plugin_hooks.go"
  - "plugins/trysm/hooks/**"
---

A plugin hook command that calls a program a machine may not have, such as `timeout`, checks that it runs before using it, and its test runs the command with a `PATH` without it (builder-guard-fail-closed-5).
