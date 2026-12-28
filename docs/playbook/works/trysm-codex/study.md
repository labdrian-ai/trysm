# How Codex loads trysm

The rows marked "source" were run afterwards: [baseline.md](baseline.md), which contradicts in part the row "Questions with options".

Studied on 2026-12-23 on codex-cli 0.167.0: its source at the tag `rust-v0.167.0` (`086ccc83`), and the installed command in a `HOME` and a `CODEX_HOME` of its own. No model was called, so nothing here says how a model follows the skills. "Run" is what the command showed; "source" is what the code says and nobody ran.

| Part of trysm | In Codex | Evidence |
|---|---|---|
| Install | Works as it is: a copy of `plugins/trysm`, with its `.claude-plugin/plugin.json`, was added from a local marketplace with a `.claude-plugin/marketplace.json`. The published marketplace, of type `git-subdir`, was not tried. | run: `codex plugin marketplace add`, `codex plugin add trysm@trysm`, exit 0 |
| Skills | The 27 load, as `trysm:<name>`, and `_shared` is listed too as if it were a skill. | run: `skills/list` of `codex app-server`, no errors |
| Hooks | The 38 load with no warning, all `untrusted`: the user has to trust them before they run. | run: `hooks/list` |
| The `if` filter of a hook | A hook of Codex has no such field, so the hooks that use it would run on every shell command. | source: `protocol/src/hooks.rs:150` |
| The path of the plugin in a skill | 17 files of the skills name `${CLAUDE_PLUGIN_ROOT}`, and no code that replaces it when a skill loads was found. | source: no match in `ext/skills/src`, `skills/src` and `core-plugins/src` |
| Two marketplaces in one repository | `.agents/plugins/marketplace.json` is listed before `.claude-plugin/marketplace.json`, and sources of type `git-subdir` are read. | source: `core-plugins/src/marketplace.rs:21`, `:1057` |
| Hook variables | `CLAUDE_PLUGIN_ROOT` and `CLAUDE_PLUGIN_DATA` are set. `CLAUDE_PROJECT_DIR` and `CLAUDE_CONFIG_DIR` are not, so the hooks that use them fall back to the current folder and to `~/.claude`. | source: `hooks/src/engine/discovery.rs:316`; no other mention in the tree |
| Ask before a push, a pull request, a merge or a release | The hook cannot: `permissionDecision: ask` is an unsupported value, and per the documentation the call goes on. A command rule can: `prefix_rule(..., decision="prompt")` answers `prompt` for `git push origin main` and `gh pr merge 1`, and does not match `gh pr view 1`. It does not match `git -C <dir> push` either. A plugin cannot carry rules; they are files in a `rules/` folder of the configuration. | run: `codex execpolicy check`; source: `hooks/src/engine/output_parser.rs:458`, `plugin/src/manifest.rs:19` |
| When a rule applies | Codex reads the rules when the session starts, and they match only commands made of words: with a redirection, a variable or a substitution none matches. `codex exec` never asks, so there `prompt` is a refusal. | source: `core/src/session/mod.rs:749`, `shell-command/src/bash.rs:26`, `exec/src/lib.rs:597` |
| Trust of the hooks | It is tied to a hash of the content of the plugin, so an update has to be trusted again. | source: `hooks/src/engine/discovery.rs:822` |
| The strictest rule, `prompt-user` | Only for managed configuration, so not for trysm. With `prompt`, the reviewer the user configured may answer in place of the user. | run: "invalid decision: prompt-user"; source: `execpolicy/src/decision.rs:12`, `amend.rs:111` |
| Rules at session start | Each output over 2,500 tokens is saved to a file and replaced by a preview; a hook can set its own limit. | source: `hooks/src/output_spill.rs:13`, `hooks/src/engine/mod.rs:263` |
| Agents | A plugin cannot carry them: its manifest has skills, MCP servers, apps and hooks. They are TOML files of the user or the project. | source: `plugin/src/manifest.rs:19`, `agent-roles/src/agent_role_config.rs:22` |
| Builder guard | The matcher `Agent` catches the launch, but only in the first of two versions, with the name `spawn_agent` and the fields `agent_type` and `message`. The second, used by 9 of the 12 models, has the namespace `collaboration`, so the hook gets another name that `Agent` does not match, and its message is declared encrypted. | source: `core/src/tools/registry.rs:1129`, `core/src/tools/handlers/multi_agents_spec.rs:651`, `models-manager/models.json` |
| Hooks on `Skill`, `Read` and `AskUserQuestion` | Those are not names of tools of Codex, so the hooks on them would not run. | source: no `AskUserQuestion` in the tree; `Skill` and `Read` inferred from `hook_names.rs`, not run |
| Questions with options | The tool exists only in plan mode; in the default mode it needs a flag that is off, so there the skills would ask in text. | source: `tools/src/tool_config.rs:6`; run: `codex features list` |
| Output style | Codex has none; its text would go in the rules printed at session start. | source: no mention in `core-plugins/src` |

## What it means

- Most of trysm loads with no change. What changes is a second hooks file, the engine reading the launch of an agent of Codex, and the texts of the skills that name tools of Claude Code.
- Agents and command rules need a step after the install: a skill of trysm that writes them into the user's Codex folder, after their yes.
- "The same as in Claude Code" is not reached in two places: the confirmation can be answered by a reviewer that is not the person when the user configured one, and questions have no buttons in the default mode.

## memorycard

Its MCP server is registered in the owner's `~/.codex/config.toml`, and its context and capture hooks are in `~/.codex/hooks.json`, written by hand. Its plugin is for Claude Code only (claude-code-plugin-9 of its repository). Since Codex reads that format, its plugin may load as trysm's does; not tried.

## How it can be tested with no subscription

Codex accepts a model provider with an address of its own, so a local server that answers with scripted calls could drive a real session and show every hook, rule and agent launch at no cost. Not tried. It does not show whether a real model follows the skills: that needs an account.
