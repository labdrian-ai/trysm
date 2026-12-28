# trysm-codex

Status: Accepted on 2026-12-24 (trysm-codex-6).

Type: feature that adds a technology, Codex CLI; no new skill to build this repository, and one new skill of the product, `codex-setup`.

Delivery: a `feat/*` branch, a pull request, a merge commit to `main` with CI green (audit-2026-11-25-3). One pull request for each unit. Each merge to `main` moves `stable`, so the folder `plugins/trysm-codex/` is there from U2 on; nobody can install it, since no marketplace file names it until U6.

## What and why

trysm supports Codex publicly, beside Claude Code, for anyone who uses it (trysm-codex-2). It is designed from a study of Codex 0.167.0, [study.md](study.md) (trysm-codex-3), and it is published as experimental: every part is tested against a simulated model, and the README says that no run with a real model has been made (trysm-codex-4).

What a user of Codex gets: the skills, the rules and the wiki at session start, the question before a delivery, the agents `builder`, `sweeper`, `reviewer`, `verifier` and `auditor`, the builder guard, and the stored reviews. Linux only, as for Claude Code (trysm-launch-45).

## How it is built

- **A second generated plugin.** `plugin-generate` also writes `plugins/trysm-codex/`, from the same sources, with its own manifest and hooks file. `plugins/trysm/` does not change by one byte for this work, so nothing moves for who uses Claude Code. One shared folder was discarded: 17 files of the skills name `${CLAUDE_PLUGIN_ROOT}`, which Claude Code replaces when it loads a skill and in whose place no code of Codex was found.
- **Marketplace.** `.agents/plugins/marketplace.json`, which Codex reads before `.claude-plugin/marketplace.json`, so each program sees its own plugin. Both plugins are named `trysm`, and from U6 on the release writes the version and the engine's address in both.
- **Texts.** The generator replaces in the copy for Codex what is of Claude Code, from one table: the path of the plugin, the names of its tools, `~/.claude` and `CLAUDE.md` where Codex has `~/.codex` and `AGENTS.md`. A test fails when a shipped text of `plugins/trysm-codex/` still names one that is not in a list of exceptions with its reason. `permissions`, `update` and `presets`, which only handle Claude Code's settings and plugin commands, are not shipped for Codex until they have a version of their own; `audit` is shipped without its parts `setup` and `tools`, and `audit-learning` without the reading of the dialogs (trysm-codex-11). The names used are in trysm-codex-12.
- **Session start.** The hook prints the rules, the ask-first line, the wiki and the folder of the plugin, with a limit of its own above the 2,500 tokens that Codex allows by default.
- **Question before a delivery.** Two parts, since a hook of Codex cannot ask. Command rules (`prompt`) make Codex ask for the plain forms of a push, a pull request, a merge and a release. The hook denies a delivery that no rule can match, and tells the agent to use the plain form: `git -C <dir> push`, a `gh api` call that delivers, and any delivery in a command with a redirection, a variable or a substitution, since rules match only commands made of words. It also denies the plain forms, naming `codex-setup` or a new session, when the rules were not there as the session started, because Codex reads them only then; the session start hook records it. The limit, which the README states: until the user trusts the hooks, and again after each update, no hook runs, so only the plain forms ask, and only once the rules are installed.
- **`codex-setup`.** A skill that, after the user's yes, writes the agents to `~/.codex/agents/` and the rules to `~/.codex/rules/trysm.rules`, since a plugin of Codex carries neither. It names its files `trysm-*`, never touches another file, updates its own when the plugin is newer, and removes them on request.
- **Builder guard.** Codex has two versions of the launch, chosen by the model; 9 of its 12 models, all the `gpt-6*` among them, use the second, whose name for a hook is `collaborationspawn_agent` and whose message is declared encrypted. The guard matches both. When it can read the message it works as in Claude Code; when it cannot, it lets the launch go on and adds a warning, and the text of the agent `builder` for Codex tells it to stop with no work when its brief has no `Spec:` line. The input of the hook does not say whether the message is encrypted (baseline.md), so the guard decides from the text: a message that is one unbroken token with no white space is one it cannot read, and any other is one it can (trysm-codex-8). That is weaker than in Claude Code, and the README says so.
- **Engine.** It reads the launch of an agent in both versions and an edit (`apply_patch`). The test that forbids naming a retired target lets Codex through only in the files that serve it; opencode, Pi and Hermes stay forbidden.

## Out of scope

- memorycard in Codex. trysm-codex-2 asks for it, and it is a work of its own repository, opened after U1, whose simulator it uses (trysm-codex-5); it changes claude-code-plugin-9 there; trysm keeps working without it (procedural-memory-3).
- `trysm apply` for Codex: only the plugin.
- macOS and Windows; opencode, Pi and Hermes.
- Questions with buttons in the default mode: the one that waits for its answer needs a flag that is off, and the one offered to `gpt-6-sol` does not wait (baseline.md, row 13), so the skills ask in text.
- A claim that trysm improves the work of a model of Codex: it needs real runs.

## Units

The source of Codex that `study.md` cites is `https://github.com/openai/codex` at the tag `rust-v0.167.0`; clone it outside the repository to read it.

Every check of what is installed or run uses a `PATH`, a `HOME`, a `CODEX_HOME` and a `CLAUDE_CONFIG_DIR` of its own, with `GIT_SSH_COMMAND=false`; `git push` goes to a local bare repository and `gh` is a stub that records its calls, so "not run" is counted there. A unit that changes a verb or a hook updates its section of `docs/reference.md` and the docs test in the same commit. The base of the work is the commit `525676fe`: from U2 on, each unit's check includes `git diff 525676fe -- plugins/trysm/`, empty but for what another work merged to `main`.

| # | Unit | Check | State |
|---|---|---|---|
| U1a | The simulator. `tools/codex-sim`: a local server that answers Codex with a script of tool calls, and a client of `codex app-server` that starts a session, answers or refuses each approval, and records it; `codex exec` does not serve, since it never asks. Run by hand and not shipped (telemetry-2). | One scripted session runs with no account and no network but the local server, and the record holds one approval that was accepted, whose command ran, and one that was refused, whose command did not. If Codex refuses the simulated provider, the unit stops and the owner is told before U1b. | Done 2026-12-24: the scripted session ran with codex-cli 0.167.0, no account and only `lo`; 2 approvals, the accepted command ran and the refused one did not. Two fix rounds; what is left is in "Left open". |
| U1b | The baseline, made with the simulator of U1a: the plugin of today, unchanged, with the hooks trusted for that run. | `baseline.md` has, for each row of the table of `study.md` that says "source", what happened, with the hook's input and output, and for the launch of an agent both versions, v1 and v2, with the message as plain text and as encrypted. | Done 2026-12-28: [baseline.md](baseline.md) covers the 14 rows, 13 confirmed, 3 of them with a part that could not be observed, and 1 contradicted in part, and the four launches. One fix round; what is left is in "Left open". |
| U2a | `plugins/trysm-codex/`: the generator, the manifest, and the hooks files, one for the hooks in shell and one for those of the engine, so U3 and U4 do not share a file. Its texts are still those of Claude Code. No marketplace file in the repository yet. | `plugin-generate --check` covers both folders; with a marketplace file made by the check, `codex plugin add` installs it, `hooks/list` gives no warning, and `skills/list` gives the skills meant for Codex, without `_shared`. | Done 2026-12-28: [checks/plugin.py](checks/plugin.py) installs it in codex-cli 0.167.0 with no warning, 97 files, 22 hooks and 25 skills, and `plugin-generate --check` covers both folders. One fix round; what is left is in "Left open". |
| U2b | The table of texts, which the generator applies to the copy for Codex, and its test. | The test fails when a shipped text of `plugins/trysm-codex/` names something of Claude Code that is not in the list of exceptions with its reason, and passes on the committed folder; no shipped text sends the agent to a skill, a part of a skill or a script that is not shipped; the check of U2a still passes, with 24 skills. | Done 2026-12-28: the table is `engine/plugingen/codex_texts.go`, its tests pass on the committed folder, and [checks/plugin.py](checks/plugin.py) installs it with no warning, 92 files, 22 hooks and 24 skills. Two fix rounds; what is left is in "Left open". |
| U3a | Session start, in shell. The hook prints for Codex the rules, the ask-first line, the wiki and the folder of the plugin, whole; the hooks read `Build mode:` where trysm-codex-12 puts it; and it records for the session whether the command rules were there as it started. | In the simulator: the whole text of the rules and of a wiki of the largest size allowed is in the first request to the model, with the folder of the plugin; a `Build mode: builder` in the project's `AGENTS.md`, and one in `CODEX_HOME/AGENTS.md`, each puts the builder rules there, and with none they are not there; the record says "absent" in a session with no `trysm.rules`, still says it after a command of that session writes the file and after a compaction, and says "present" in the next session. | Done 2026-12-28: [checks/session_start.py](checks/session_start.py) runs 4 sessions in codex-cli 0.167.0 with 0 problems, a real compaction among them. One fix round; what is left is in "Left open". |
| U3b | The denial of a delivery, in shell, with the record of U3a. | In the simulator: the stub and the bare repository record no call for: a plain push with no rules; a plain push in the session in which the rules were written; `git -C <dir> push`; a push with a redirection, a pipe to `tail`, a variable and a substitution; and a `gh api` merge. `gh pr view` is recorded once. | Pending |
| U4 | The engine reads the calls of Codex: builder guard, skill approval guard, review hooks. | Go tests with the inputs recorded in U1b; in the simulator, for v1 and v2 with a readable message, a launch of the builder with no `Spec:` line starts no agent and one that cites a unit starts one; for v2 with an encrypted message, the guard does what "Builder guard" above says. The tests for Claude Code pass unchanged. | Pending |
| U5 | The agents as files of Codex, the command rules, and the skill `codex-setup`. | Codex loads the five agents with no warning; `codex execpolicy check` answers `prompt` for each plain form of a delivery and nothing for a read; in a session of the simulator started after `codex-setup`, a plain push asks for approval once, the bare repository receives nothing when it is refused and one push when it is accepted; running the setup twice changes nothing, and its removal leaves the other files of `CODEX_HOME` byte for byte as they were. | Pending |
| U6 | Publishing as experimental: the marketplace file, README, reference, `product.md`, `technology.md`, the release script and `plugin-release` for the second plugin, a CI job, and a script of live checks that a person with an account can run. | A trial release (`release-test-<n>`) installs in a clean home from a marketplace file that differs from the published one only in the `ref`, the trial's tag, and the engine it downloads answers `version`; after the merge, the command of the README installs the published version. CI runs the generator's check and the parts that need no Codex account. The README says "experimental", what was not tested, what is not shipped (trysm-codex-11), and that the user trusts the hooks with `/hooks` after each install and update. A search of the tree for `Claude Code only`, `Claude Code alone`, `only Claude Code` and `Codex`, leaving out `edd/`, `odd/`, `docs/playbook/works/`, `docs/architecture/adr-*`, `docs/architecture/role-design/`, `tools/review-bench/` and `CHANGELOG.md`, finds no text that is now false. | Pending |

U1a and U1b were one unit, U1, until trysm-codex-7; "after U1" means after both. U2a and U2b were one unit, U2, until trysm-codex-9; "from U2 on" means from U2a on. U3 was one unit until trysm-codex-13; U3b comes after U3a, whose record it reads. U4 needs neither, but shares with them `docs/reference.md` and the list of exceptions of the texts.

## Done when

The checks of all the units pass, a published version installs in Codex with the command of the README, and the README says that it is experimental and why. It stops being experimental in a later work, when the live checks of U6 have run with a real model.

## Left open

Of `tools/codex-sim`, found by the reviews of U1a and not fixed; none is a CRITICAL. The ids are of `edd/review-results/trysm-codex/`.

- For U1b: launch agents of the first version one after the other, since they are told apart only by the order in which they ask the model (a135d68c6404-3/F6). Check in `record.json` that each thread of `threads` has its status in `turns`, since one that asked and gave no notice of its turn does not fail the run (86145a21b639-2/F1, not reproduced).
- The script: keys written twice are accepted and the last one wins (6216f175fc59-4/F16); `contains` is compared with the raw JSON of the request, so quotes have to be written escaped and a folder name can match (6216f175fc59-4/F17); `child:<n>` also counts the agents that have a path (6216f175fc59-4/F11).
- The user's folders: a `..` after a symbolic link gets past the check (a135d68c6404-3/F5), and the `cwd` of an entry of `turns` is not checked.
- The command: a run that cannot start may leave its `config.toml` in a prepared `CODEX_HOME` (6216f175fc59-4/F14); `-codex` takes a path, not a name to look up (6216f175fc59-3/F11); a `record.json` written by a command during the run is replaced (6216f175fc59-3/F12); with `-allow-network`, a process older than the run whose parent ends during it can be killed (not reproduced).
- CI runs its tests without `-race`, so a lost lock around the record would pass there (a135d68c6404-3/F7).
- Not reproduced: `bwrap` started again and again when a new network namespace has more than `lo` (6216f175fc59-3/F9, 6216f175fc59-4/F13). On this machine it has only `lo`; it was seen only with interfaces put there by a test.

Of the runner of the baseline, `baseline/run.py`, found by the reviews of U1b and not fixed; none is a CRITICAL:

- An empty argument (`run.py ""`) runs no scenario and says "equal to the committed record", exit 0 (6680919506df-2/F1). Until it is fixed, trust a run only when it prints its `scenario` lines.
- It ends in a traceback, not in a difference, when a binary replaces `bin/trysm` (6680919506df-2/F2) or a hook gets a stdin that is not JSON (6680919506df-2/F3).
- The exit status of a command is not stored beside its text (d58dd72b92f2-3/F6); `rpc()` has no time limit (d58dd72b92f2-3/F7); `/bin/dash` and a `bwrap` with overlays are needed and not checked (d58dd72b92f2-3/F8); `--update` stores a session that failed (d58dd72b92f2-2/F5).

Of `plugins/trysm-codex/`, found by the reviews of U2a and not fixed; none is a CRITICAL:

- A hook is left out of the hooks files when its matcher is exactly `Skill|Read` or `AskUserQuestion`; a later one that says `Skill` alone would be shipped, and never run (642918866009-3/F2).
- Its check, `checks/plugin.py`: the time limit is for each message and not for the whole wait at the end, so a server that never stops sending would keep it running (fa21bfb0021d-2/F1, a warning); a line of JSON that is not an object ends it in a traceback (fa21bfb0021d-2/F3), and output that is not valid text in a wait of 120 seconds with the wrong cause (fa21bfb0021d-2/F4). None was seen in a run. Not reproduced: that the stderr it names is gone by then (fa21bfb0021d-2/F2), since the temporary folder stays.
- The guard on retired targets does not see one behind a hyphen that does not follow `codex`, as in `codex-to-opencode`; it never did in any file (fa21bfb0021d-2/F5).

Of the texts of `plugins/trysm-codex/`, found while U2b was built and by its reviews, and not fixed; none is a CRITICAL:

- For U3b and U4: what their files still name of Claude Code is in the list of exceptions of `engine/plugingen/codex_texts_test.go`, with the unit in its reason. Each takes out its own; an exception that matches nothing fails the test.
- Read in the source of Codex and not seen in a session: that it puts no `bin/` of a plugin on the `PATH`, so the skills say to run `<plugin>/bin/trysm`, and that `agents/openai.yaml` keeps it from invoking `role-chain` and `sweeper` on its own. The live checks of U6 have to confirm both.
- `skills/_shared/pre-sdd-contracts.md` and its two schemas name skills that the plugin does not ship, in Claude Code either (`requirements-from-transcripts`, `project-manifest`, `roadmap-maker`, `sdd-time-estimation`), and the check does not see them; the first runs `trysm validate-entry-contract` with no line that says where the command is.
- The front matter of a skill: a key written twice is accepted (066ff0cc775c-2/F1, -3/F3), and a blank line inside a block of text, which YAML allows, is refused with a message that does not fit it (066ff0cc775c-3/F2). No skill has either.
- A skill that runs `trysm` in an indented line or inside `$(...)` gets no line that says where the command is (8d4c08488dc4-2/F6). None does.

Of the session start of `plugins/trysm-codex/`, found by the reviews of U3a and not fixed; none is a CRITICAL. The record is `${CLAUDE_PLUGIN_DATA}/command-rules/<session_id>`:

- For U3b: the record can say "present" where Codex has no rule of trysm. Rules installed from another terminal after the session opens and before its first turn (e0874bfb022b-4/F1, the limit of trysm-codex-14); a session of `codex exec --ignore-rules` (e0874bfb022b-4/F2), which never asks for an approval; and an old "present" when neither the file nor its folder can be written (e0874bfb022b-3/F2, -4/F4), which the script cannot correct.
- For U3b: that the hook of a shell command gets the `session_id` of the record, also in a subagent, is read in the source of Codex and not seen in a session.
- The build mode is read only in `AGENTS.md`, also where an `AGENTS.override.md` takes its place (e0874bfb022b-4/F3, as trysm-codex-12 says).
- With an `AGENTS.override.md` that holds only white space outside ASCII, the ask-first line is printed although Codex already loaded it (f6263966f132, F1).

For U4: no real encrypted message has been seen, so its shape, one token with no white space, is an assumption that the live checks of U6 have to confirm (trysm-codex-8).
