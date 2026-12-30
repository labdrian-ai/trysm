# Codex facts for trysm

Learned in the work trysm-codex, 2026-12-24 to 2026-12-30, with codex-cli 0.167.0. "Source" marks what was read in https://github.com/openai/codex at the tag `rust-v0.167.0` or in the spec's study of it and not singled out in a session. Check a fact again when the pinned version of `.github/workflows/ci.yml` changes.

## Start, network and login

- With its `plugins` feature on, Codex fetches `github.com/openai/plugins` at startup, even with an empty `HOME` and a local provider: an isolated run needs a network namespace.
- `codex --version` alone writes under `~/.codex/tmp`, so it needs a `CODEX_HOME` of its own too.
- `app-server` with no login and no network starts a thread and a turn, then waits for the network until it is killed: a run with an account needs a time limit of its own.

## Command rules and approvals

- Codex reads command rules when a session starts, and they match only commands with no redirection, variable or substitution (source).
- `codex exec` never asks for approval, so a `prompt` rule there is a refusal (source).
- `sandbox_permissions: "require_escalated"` is refused before asking when the approval policy is `never`, so a skill that needs it gives the user the command (source).
- tree-sitter-bash parses `unsetenv` as it does `unset`, so Codex compares no rule for the whole script.

## Hooks

- Trust of a plugin's hooks depends on a hash of the plugin's content (source).
- `codex app-server` ignores `--dangerously-bypass-hook-trust`; `config.bypass_hook_trust: true` in `thread/start` runs untrusted hooks for one session, those of a plugin too. `config/batchWrite` of `hooks.state` trusts them as `/hooks` does.
- `hooks/list` gives each command with `${CLAUDE_PLUGIN_ROOT}` and `${CLAUDE_PLUGIN_DATA}` already replaced: replace them before comparing with a hooks file.
- Of a hook that fails Codex shows only `hook exited with code N`; a message for the user goes in `systemMessage` with exit 0.
- `SessionStart` runs at the first turn, not as the session opens, and a subagent runs `SubagentStart` in its place (source).
- An inherited `CLAUDE_PROJECT_DIR` is passed on to the hooks, so a hook uses its own folder.
- Only the `updatedInput` of the `PreToolUse` hook that finishes last is applied, so two hooks that rewrite one call race.
- The input of a hook is one line of JSON with `tool_name` before `tool_input`; a top-level `agent_type` is the subagent that calls, not the one launched.
- A matcher that is a regular expression on the end of a tool's name also selects an MCP tool of that name: leave out `mcp__` before reading an argument.
- The `tool_input` of `exec_command` holds only the command; the folder and the shell are in the `commandExecution` item of the messages.

## Agents

- There are two versions of `spawn_agent`, chosen by the model; the second has another hook name and a message declared encrypted (source).
- A child of the first version calls itself `/root`, like the main thread, and one of the second `/root/<task_name>`. The message of a second-version launch reaches the child as `encrypted_content`, unless the call has `encrypted_function_args: []`, and then as plain text.
- The input of a `PreToolUse` hook is the same for a plain and an encrypted launch of the second version.
- The first version ignores a field it does not know and the second refuses it, so a rewrite gives back the input exactly.
- A hook of a first-version subagent gets the `session_id` of the parent, and its approval request the `threadId` of the child.
- A second-version child runs at the same time as its parent, whose next tool call can start before the child's `SubagentStop`: a snapshot at that hook does not say who changed a file.
- An agent file with an unknown key is refused with a warning; `sandbox_mode` is accepted and ignored (the second, source).

## Skills, patches and output

- Skills are listed to a child agent with shortened paths (`r1/<skill>/SKILL.md`) and a table `Skill roots`: a check that looks for the absolute path of a `SKILL.md` finds nothing.
- Nothing is sent to the model about a skill with `allow_implicit_invocation: false`.
- A tab or a CR inside the path of a patch is dropped after `..` is resolved: a guard that compares the name cleans the path before the drop and again after it.
- The output of a command is kept whole up to about 1 MiB, and past it only the start and the end.

## Marketplace

- `plugin marketplace upgrade` reinstalls a plugin only when the repository of the marketplace moved; when only the branch of its `ref` did, `plugin add` takes the new version.
- Git marketplaces are upgraded as `codex app-server` starts, so a plugin can change version with no command of the user.
- `codex plugin marketplace add` refuses a `file://` address: to rehearse an update, serve the repository with `git http-backend` on the loopback.

## Checks with `tools/codex-sim`

- It refuses the `HOME` and `CODEX_HOME` of its own process as `-home` and `-codex-home`: a runner gives it a different pair.
- It refuses a script with `config` lines once `codex plugin add` has written `config.toml`: settings go through `codex_args` with `-c`.
- A compaction is provoked with `-c model_auto_compact_token_limit=1000` and a long tool output; the script needs one more response, the summary.
- `record.json` has `approvals: null`, not an empty list, when Codex asked for none.
- A blocked end of a turn is a `hook/completed` with `eventName` `stop` and `status` `blocked`, and its reason stays in every later request.
- The notice of the end of a first-version child can reach the parent after its last scripted answer and ask the model once more: script a spare answer and accept only the failure that says it was not used.
- Managed configuration is tried without touching the machine with `bwrap --overlay-src /etc --tmp-overlay /etc` and a `requirements.toml` in it.
- A `CODEX_HOME` under `/tmp` can be written by the sandbox of Codex: set `sandbox_workspace_write.exclude_slash_tmp` and `exclude_tmpdir_env_var` in the thread's config, or a command run outside the sandbox proves nothing.
- `ubuntu-latest` is Ubuntu 26.04, whose AppArmor profile `bwrap-userns-restrict` takes the capabilities from what `/usr/bin/bwrap` runs: one `bwrap` works and one inside another fails, so a probe for Codex in an isolated check nests two.
