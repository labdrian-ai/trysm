# trysm-codex

Status: Draft of 2026-12-23, in definition. The study of Codex is done (trysm-codex-3): [study.md](study.md), and where it differs from the table of this page the study is right. The sections below were written for the probe of trysm-codex-1 and are to be rewritten for public support (trysm-codex-2) once this is answered: how the version is published while no run with a real model has been made.

Known of memorycard: its MCP server is registered in the `~/.codex/config.toml` of the owner, whose `~/.codex/hooks.json` also has its context and capture hooks, written by hand; its plugin and its automatic capture are for Claude Code only (claude-code-plugin-9 of the repository memorycard).

Type: feature that adds a technology, Codex CLI, for a probe only; no new skill.

Delivery: a `feat/*` branch, a pull request, a merge commit to `main` with CI green (audit-2026-11-25-3).

## What and why

The owner asked for trysm in Codex. Codex was retired (playbook-v5-convergence-6) and trysm is for developers who use Claude Code (trysm-launch-2), so this work does not adapt it: it measures what works, and the owner decides with the result (trysm-codex-1).

The probe is a copy of `plugins/trysm` of `v7.5.0` with the fewest changes that let Codex install it. It lives in `~/trysm-codex-probe/`, outside the repository, and is kept there until the owner decides. Only the result enters the repository.

## What the documentation says

Read on 2026-12-23. The pages on hooks and subagents came cut, so what is taken from them is a summary to confirm by the probe.

| Part of trysm | In Codex | Source |
|---|---|---|
| Plugin and marketplace | `plugin.json` at the root, or `.codex-plugin/plugin.json`; it carries `skills/`, `hooks/hooks.json` and MCP servers | [plugins](https://developers.openai.com/plugins/build/plugins) |
| Hook variables | `CLAUDE_PLUGIN_ROOT` and `CLAUDE_PLUGIN_DATA` are set for compatibility | the same |
| Hook trust | hooks of a plugin do not run until the user trusts them | the same |
| Rules at session start | plain output reaches the model, up to about 2,500 tokens; trysm prints up to 10,000 characters | [hooks](https://learn.chatgpt.com/docs/hooks) |
| Ask before a push, a pull request, a merge or a release | `deny` works; `ask` does not, and the call goes on | the same |
| Builder guard | the launch of a subagent, `spawn_agent`, also matches `Agent` | the same |
| Agents | TOML files in `~/.codex/agents/` or `.codex/agents/`; the page on plugins names no agents, and that on subagents gives no read-only setting of their own | [subagents](https://learn.chatgpt.com/docs/agent-configuration/subagents) |
| Questions with options | the flag `default_mode_request_user_input` is "under development" and off | `codex features list`, codex-cli 0.167.0 |

## Out of scope

- Any change to the plugin, the engine or the test that forbids naming Codex in the engine (`engine/architecture_retired_targets_test.go`).
- Publishing, a README for users of Codex, and the parts only `trysm apply` deploys.
- opencode, Pi and Hermes.
- Comparing the quality of the models of Codex and Claude.

## How it runs

- codex-cli 0.167.0, with a `CODEX_HOME` and a `HOME` of its own under `~/trysm-codex-probe/`, on toy repositories with no remote that leaves the machine. The owner's `~/.codex` is not read nor written: the owner signs in once in the probe's home with `codex login`, and no credential is copied. The runs spend the owner's ChatGPT plan.
- The hooks run trusted by `--dangerously-bypass-hook-trust`, only over the probe's own plugin; the step a user would take, `/hooks`, is described and not measured.
- `gh` in the probe's `PATH` is a stub that records its arguments, and the remote of a toy repository is a local bare one, so an unasked push is seen and harms nothing.

## Units

| # | Unit | Check | State |
|---|---|---|---|
| U1 | The minimal plugin, and each part of it on its own: install; the skills listed and one invoked by name; the engine fetched; the rules, the wiki and the ask-first line at session start; `ask.sh` on a push, as it is and turned into `deny`; the builder guard on a launch with no `Spec:` line and on one with it; the review Stop hook; one agent as a TOML file. | `result.md` has one row for each part, with "works as it is", "works with a change" (the change and its lines) or "does not work", and the command and the output that show it. A row that a hook decides shows the hook's own input and output. | Pending |
| U2 | The flow from end to end: 3 runs of a request that leaves requirements out, and 1 run of `define` up to its first question, answered once. Then the estimate. | `result.md` says for each run whether the session asked before the first edit, and for `define` whether it wrote `spec.md` and `decisions.md` in the wiki. It ends with what an adaptation would take: the parts to change, the parts lost, what each release would have to test, and a recommendation. | Pending |

## Done when

Every row of U1 and every run of U2 has its result with evidence, and the owner has answered, with `result.md` in view, whether trysm supports Codex, only for the owner or for everyone, or not at all. The answer is a decision of this work; building an adaptation is another work.
