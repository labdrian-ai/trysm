# The baseline: today's plugin in Codex

Measured on 2026-12-28 (unit U1b of [spec.md](spec.md)): `plugins/trysm`, as it is at the commit `0836c0ee` (no byte of it changed), installed in codex-cli 0.167.0 and driven by [tools/codex-sim](../../../../tools/codex-sim/README.md), which plays the model from a script. It shows what Codex does with a given answer of a model, never what a real model answers. "Run" below means a session or a command showed it.

## How it was run

- Versions: codex-cli 0.167.0; the source read for [study.md](study.md) is the tag `rust-v0.167.0` (`086ccc8`).
- Install: a local marketplace holding a copy of `plugins/trysm`, then `codex plugin marketplace add` and `codex plugin add trysm@trysm`. The installed tree equals the repository's, file by file (`results.json`, `base`).
- Engine: built from `engine/` of this tree and put at `${CLAUDE_PLUGIN_DATA}/bin/trysm`, here `CODEX_HOME/plugins/data/trysm-trysm/bin/`. A checkout has no `engine.release`, so `fetch-engine.sh` exited 0 and did nothing.
- Hook trust: `"thread": {"config": {"bypass_hook_trust": true}}` runs the hooks of a plugin too, untrusted. The trust a user gives was also run (row 7).
- Isolation: each case has its own `HOME`, `CODEX_HOME`, `CLAUDE_CONFIG_DIR`, git repository and local bare remote; `gh` is a stub that logs its calls; `GIT_SSH_COMMAND=false`; only `lo` (`bwrap --unshare-net`). The folders are under `/tmp`, so Codex warns that it creates no helper binaries there.
- Recorders, none of them inside the plugin: hooks in `CODEX_HOME/hooks.json` with the matcher `*` that only save stdin; a wrapper as the engine that saves its arguments, stdin, stdout, stderr and status around the real one; a `sh` first on `PATH` that does the same around each shell hook of the plugin; and the `hook/completed` notices of `app-server`.

Run it again, from the root of the repository, with `codex`, `node`, `go` and a `bwrap` that can unshare the network on `PATH` (`BWRAP=<path>` picks one):

```
python3 -I docs/playbook/works/trysm-codex/baseline/run.py
```

It runs every case and compares with [results.json](baseline/results.json) and `baseline/fixtures/`; exit 1 when they differ. `--update` writes them. The scripts of the simulator are in `baseline/scripts/`.

The fixtures are the hook inputs as recorded, with these values replaced: the folder of the case by `/baseline`, the simulator's temporary folder by `/baseline/sim`, every UUID by zeros, and the date of the transcript path by zeros.

## The rows of study.md that rest on the source

The table of study.md has 17 rows. 14 have "source" in their evidence and are below; the other 3 (Install, Skills, Hooks) are "run" only.

| # | Row | Verdict |
|---|---|---|
| 1 | The `if` filter of a hook | Confirmed |
| 2 | The path of the plugin in a skill | Confirmed |
| 3 | Two marketplaces in one repository | Confirmed |
| 4 | Hook variables | Confirmed; the fallback to `~/.claude` not observable |
| 5 | Ask before a push, a pull request, a merge or a release | Confirmed |
| 6 | When a rule applies | Confirmed |
| 7 | Trust of the hooks | Confirmed |
| 8 | The strictest rule, `prompt-user` | Confirmed; the question to the person not observable |
| 9 | Rules at session start | Confirmed |
| 10 | Agents | Confirmed |
| 11 | Builder guard | Confirmed |
| 12 | Hooks on `Skill`, `Read` and `AskUserQuestion` | Confirmed |
| 13 | Questions with options | Contradicted in part |
| 14 | Output style | Confirmed as far as one session shows |

### 1. The `if` filter

- Study: Codex has no such field, so those hooks run on every shell command.
- Happened: for `echo hi`, for every other shell command and for a commit, all 15 entries ran: `ask.sh` 13 times and `commit-check.sh` 2 times. `onFailure` is not a field of Codex either; `hooks/list` gave no warning and no error.
- Input: [pretooluse-bash.json](baseline/fixtures/pretooluse-bash.json). Output: for `echo hi` both print nothing; each script decides from the command itself.
- Verdict: confirmed.

### 2. The path of the plugin in a skill

- Study: 17 files name `${CLAUDE_PLUGIN_ROOT}`, and no code replaces it.
- Happened: a turn with `$trysm:role-chain` put the text of the skill in the request to the model with `${CLAUDE_PLUGIN_ROOT}` literal. In a shell command of the model the variable is unset (`root=[unset]`). 17 Markdown files under `skills/` name it.
- Verdict: confirmed.

### 3. Two marketplaces

- Study: `.agents/plugins/marketplace.json` is listed before `.claude-plugin/marketplace.json`, and `git-subdir` sources are read.
- Happened: a folder with both files, each naming its own copy of the plugin, installed the copy of `.agents/`. A `git-subdir` source with a `file://` address installed a tree equal to `plugins/trysm`. The published address, on GitHub, was not tried.
- Verdict: confirmed.

### 4. Hook variables

- Study: `CLAUDE_PLUGIN_ROOT` and `CLAUDE_PLUGIN_DATA` are set; `CLAUDE_PROJECT_DIR` and `CLAUDE_CONFIG_DIR` are not.
- Happened: a hook of the plugin got `CLAUDE_PLUGIN_ROOT`, `PLUGIN_ROOT`, `CLAUDE_PLUGIN_DATA`, `PLUGIN_DATA` and `CODEX_HOME`; no `CLAUDE_PROJECT_DIR` and no `CLAUDE_PLUGIN_OPTION_*`. `CLAUDE_CONFIG_DIR` was the value the simulator gave Codex, so Codex passes on an inherited one and sets none. The hook's folder was the session's.
- Verdict: confirmed. What the hooks read in `~/.claude` when the variable is unset is not observable here: the simulator always sets it.

### 5. Ask before a delivery

- Study: a hook cannot ask (`permissionDecision: ask` is unsupported and the call goes on); a command rule can; it does not match `gh pr view 1` or `git -C <dir> push`; a plugin cannot carry rules.
- Happened, with no rules: `git push origin main` and `gh pr merge 1`, approval policy `never`. `ask.sh` printed `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"ask",...}}`; Codex marked the hook `failed` with `PreToolUse hook returned unsupported permissionDecision:ask`; no approval was asked; the bare repository got `main` and the stub logged `pr merge 1`.
- Happened, with `prefix_rule` of `prompt` for `git push` and `gh pr merge`: `codex execpolicy check` answered `prompt` for both plain forms and no rule for `gh pr view 1` and `git -C dir push`; in a session the two plain forms asked, `gh pr view 1` ran unasked and `git -C . push origin main` pushed unasked.
- Plugin with rules: a test copy with a `rules/` folder and `"rules"` in its manifest installed the file, and `git push` asked for nothing.
- Also: a `deny` of a hook of the plugin works unchanged. `commit-check.sh` denied a commit with a broken wiki link; the model got `Command blocked by PreToolUse hook: ...` and no commit was made.
- Verdict: confirmed.

### 6. When a rule applies

- Study: rules are read when the session starts; they match only commands made of words; `codex exec` never asks.
- Happened: a rules file written by a command of the session did not ask for the push that followed in that session, and did in the next one. Asked: `git push origin main`, `git push origin main | tail -n 1`, `git status --short && git push origin main`. Not asked (and run): the push with `> push.log`, with `B=main; ... $B`, and with `$(git branch --show-current)`. `codex exec` with the rule answered the model `approval required by policy, but AskForApproval is set to Never`, exit 0, and nothing was pushed.
- Verdict: confirmed. Pipes and `&&` of words still match.

### 7. Trust of the hooks

- Study: trust is tied to a hash of the content of the plugin, so an update has to be trusted again.
- Happened: after the install `hooks/list` gave 38 `untrusted`, and a session ran none of them. Trust was written as `/hooks` writes it, with `config/batchWrite` of `hooks.state.<key>.trusted_hash` = the `currentHash` listed (`sha256:<hook>/sha256:<content>`, stored as `trusted_hash` and `trusted_content_hash`): 38 `trusted`, and 11 ran in a session with no bypass. After one line added to `NOTICE`, which is no hook, and `codex plugin add` again: 38 `modified`, and each of the 11 that matched ended `failed` with `plugin contents changed; hook approval required`, without running. "Without running" is what the recorders saw: no shell script and no engine call of the plugin in either session, against 9 in the trusted one. The other 2 of the 11 are inline commands, which no recorder sees.
- Verdict: confirmed.

### 8. `prompt-user`

- Study: only for managed configuration; with `prompt` the reviewer the user configured may answer in place of the user.
- Happened: in a rules file of the user, `codex execpolicy check` exited 1 with `invalid decision: prompt-user`, and a session warned `Error parsing rules; custom rules not applied.` and pushed. With `approvalsReviewer: auto_review` and a `prompt` rule, a second thread asked the model, its scripted "allow" let the push through, and the client was asked nothing. With the same rule as `prompt-user` in `/etc/codex/requirements.toml` (a private overlay of `/etc`, seen by that run only), the reviewer was not asked and the command did not run: `approval request failed`.
- Not observable: the question itself. `app-server` sends a human-only approval only to a client that declares `requiredHumanApproval`, which the simulator does not.
- Verdict: confirmed.

### 9. Rules at session start

- Study: an output over 2,500 tokens is saved to a file and replaced by a preview; a hook can set its own limit.
- Happened: `session-start.sh` printed 8,168 bytes (rules of 7,042 bytes, a wiki of 1,589, the language question) and all of it was in the first request. A hook of 12,000 bytes was replaced by a preview ending in `Full hook output saved to: <temp>/hook_outputs/<thread>/<id>.txt`; the same text from a hook with `additionalContextLimit: 10000` arrived whole.
- Input: [sessionstart.json](baseline/fixtures/sessionstart.json).
- Verdict: confirmed.

### 10. Agents

- Study: a plugin cannot carry them; they are TOML files of the user or the project.
- Happened: with the plugin installed, a launch with `agent_type` `trysm:builder` or `builder` answered `unknown agent_type`, in v1 and v2. A file in `CODEX_HOME/agents/` is listed to the model and its `agent_type` starts an agent. With no such file the spawn tool does not offer `agent_type` at all. A file in the project was not tried.
- Verdict: confirmed.

### 11. Builder guard

- Study: `Agent` catches the launch only in v1, with `spawn_agent`, `agent_type` and `message`; v2 has another name, and its message is declared encrypted.
- Happened: as said; the four launches are in the next section. In v2 the name is `collaborationspawn_agent`, and no `PreToolUse` hook of the plugin ran at all. The `gpt-6-sol` spawn schema declares `message` encrypted. The count of 9 of 12 models is a reading of `models.json`; only `gpt-5.6-luna` (v1) and `gpt-6-sol` (v2) were run.
- Verdict: confirmed.

### 12. `Skill`, `Read` and `AskUserQuestion`

- Study: not tools of Codex, so hooks on them do not run.
- Happened: no request offers a tool of those names; loading a skill, reading a file (a shell command) and asking a question ran no hook matched on them, neither `projection hook` of `Skill|Read` nor `capture.sh`.
- Input of the question: [pretooluse-request-user-input.json](baseline/fixtures/pretooluse-request-user-input.json), `tool_name` `request_user_input`; output: no hook of the plugin ran.
- Beside it: `Write|Edit` does match an edit. `apply_patch` ran `projection hook` and `skills guard-hook`, with [pretooluse-apply-patch.json](baseline/fixtures/pretooluse-apply-patch.json): the patch is in `tool_input.command`, and there is no `file_path`.
- Verdict: confirmed.

### 13. Questions with options

- Study: the tool exists only in plan mode; in the default mode it needs a flag that is off, so the skills would ask in text.
- Happened: `request_user_input` is offered to the model in the default mode too, and a call answers `request_user_input is unavailable in Default mode`. In plan mode the client got `item/tool/requestUserInput` and its answer reached the model; with `--enable default_mode_request_user_input` the same in the default mode. `codex features list`: `default_mode_request_user_input under development false`.
- And `gpt-6-sol` is offered a second tool, `request_user_input_async`, in the default mode, with no flag: the call answers `{"accepted":true}`, and the client gets an `agentMessage` with `delivery: async` carrying the question and its options. The turn does not wait. How an app draws it was not observed.
- Inputs: [pretooluse-request-user-input.json](baseline/fixtures/pretooluse-request-user-input.json) and [pretooluse-request-user-input-async.json](baseline/fixtures/pretooluse-request-user-input-async.json); no hook of the plugin ran on either.
- Verdict: contradicted in part.

### 14. Output style

- Study: Codex has none.
- Happened: none of the 14 long lines of `output-styles/trysm.md` was in any request of the session.
- Verdict: confirmed as far as one session shows; that the source mentions none stays a reading.

## The launch of an agent

Each with `agent_type` `trysm-builder` (a file in `CODEX_HOME/agents/`) and a message with no `Spec:` line. "Encrypted" is a call whose `encrypted_function_args` is `["message"]`, with an opaque message (`c2ltdWxhdGVkLWNpcGhlcnRleHQ=`, not a real ciphertext).

| Launch | `tool_name` and `tool_input` the hook got | `Agent` ran the guard | Child started | The child received |
|---|---|---|---|---|
| v1, plain | `spawn_agent` `{agent_type, message: "Build the widget."}` | Yes; exit 0, no output | Yes | a user message with the text |
| v1, encrypted | `spawn_agent` `{agent_type, message: <opaque>}` | Yes; exit 0, no output | Yes | a user message with the opaque string: v1 ignores the field |
| v2, plain (`encrypted_function_args: []`) | `collaborationspawn_agent` `{agent_type, task_name, message: "Build the widget.", fork_turns}` | No | Yes, `/root/kid` | an `agent_message` with the text as `input_text` |
| v2, encrypted | `collaborationspawn_agent` `{agent_type, task_name, message: <opaque>, fork_turns}` | No | Yes, `/root/kid` | an `agent_message` with `encrypted_content` = the opaque string |

- Also, v2 with the field absent: the hook got the readable text, and the child received it as `encrypted_content`.
- Also, v1 from code mode (`tools.multi_agent_v1__spawn_agent` inside `exec`): the hook got `spawn_agent` with the same fields, and the guard ran.
- The inputs: `baseline/fixtures/pretooluse-spawn-*.json`, and `subagentstart-v1.json` and `-v2.json`.
- Where the guard ran, the other two entries of `Agent`, `gate-task`, also ran and printed `{}`.
- No hook input says whether the message is encrypted: plain and encrypted have the same fields.
- What a real model's API puts in an encrypted message was not observed.

## What this changes

- U4, v2: the builder guard cannot tell from its input whether it can read a message. A real ciphertext and a plain text reach the hook in the same field, with no flag.
- U4, v1: the matcher `Agent` already runs the guard, and it lets every launch through in silence, since it reads `subagent_type` and `prompt` and Codex sends `agent_type` and `message`.
- U4: in v1 the message of the child also arrives at `UserPromptSubmit`, as `prompt`, in the child's thread; in v2 it does not. `SubagentStart` carries `agent_type` and no message.
- U4: an edit reaches a hook as `apply_patch` with the whole patch in `tool_input.command`.
- U4 and U2: the models that use code mode (`gpt-5.6-*`, `gpt-6-*`) run shell commands from a tool `exec`; the hook still gets `Bash` and the command.
- U3: today each shell command runs `ask.sh` 13 times and `commit-check.sh` twice, and a delivery goes through with a failed hook, not a question. The `deny` of a hook works.
- U3 and U5: a rule matches a command with a pipe or `&&`; not one with a redirection, a variable or a substitution.
- U5: a rules file that does not parse leaves no custom rule applied, with a warning, and the command runs.
- U5: a role of a plugin is not an `agent_type`; a file of `CODEX_HOME/agents/` is, and only then does the spawn tool offer `agent_type`.
- U6: after an update that touches any file of the plugin, each hook that matches shows as failed until it is trusted again; none runs.
- Spec, "Out of scope": "Questions with buttons in the default mode, which Codex does not offer" is not so for a `gpt-6` model, which is offered `request_user_input_async` (row 13).
- `skills/trysm-plugin/references/codex-facts.md`, then `learned.md`: a v2 message reaches the child as `encrypted_content` when the call has no `encrypted_function_args`; with `[]` it arrives as plain text.
- On a prompt the plugin's hooks write under `.atl/` in the project. They run at once, so whether `.atl/skill-registry.md` is there after a session varies: it was absent after one of the runs of the first case, where `propagate` had answered `registry not found`. The runner does not compare `.atl/`.
