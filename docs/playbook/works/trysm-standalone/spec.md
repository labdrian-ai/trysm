# trysm-standalone

Status: Accepted on 2026-12-19 (trysm-standalone-8).

## What and why

trysm requires the plugin `playbook@playbook` (trysm-launch-10): the skills `define`, `close` and `audit`, the rules that print at session start and the question before a push or a merge come from it, and it belongs to someone else (Andres Frei, `andresfrei/playbook`, MIT). The owner wants trysm to do the whole job alone, with no dependency on playbook (trysm-standalone-1).

The playbook layer enters trysm by copy, from `andresfrei/playbook` v5.11.5 (commit `64ffc48`, MIT, released 2026-12-16; the installed copy here is 5.7.0), and trysm owns it from then on, with no sync with upstream (trysm-standalone-1). This replaces playbook-v5-convergence-2 and, as to the dependency, trysm-launch-10.

## What is copied, and what changes

- Copied (trysm-standalone-2): the nine skills `audit`, `audit-learning`, `close`, `define`, `permissions`, `presets`, `release`, `suggest`, `update`; the agent `auditor`; the hooks `session-start`, `adopt`, `ask`, `commit-check`, `capture` and `lib`; the scripts `check-wiki.sh`, `startup-context.sh`, `settings-write.sh`, `presets.sh`, `dialog-table.sh`, `import-dialogs.sh`, `redact.sed`; and `rules.md`. Not copied: playbook's `builder` and `reviewer`, since `trysm:builder` and `trysm:reviewer` stay trysm's, and `extras/Explore.md`, since `agents/Explore.md` is already trysm's (trysm-efficiency-9).
- Changes: the plugin id (`trysm:define`, not `playbook:define`), the agent a skill launches (`trysm:reviewer`, `trysm:auditor`), `update` (it updates `trysm@<marketplace>`), `suggest` (it reads `repository` from the plugin's `plugin.json`, so issues go to `labdrian-ai/trysm`), and the wiki folder. Nothing else about what a skill, a hook or a rule does changes.
- The wiki folder of a project that starts with trysm is `docs/trysm/` (trysm-standalone-3). A project that holds `docs/playbook/` keeps being read and written there, with no cut-off date, and this repository stays on it (trysm-standalone-4). A project that holds both is decided in U1 and recorded as `agent (delegated)`.
- The manifest of `plugins/trysm/` loses `dependencies` and the marketplace loses `allowCrossMarketplaceDependenciesOn`; it gains playbook's `userConfig` keys `language`, `clean_sessions` and `builder_questions`.
- A user who still has `playbook@playbook` is told to remove it, and nothing detects it (trysm-standalone-5).

## Out of scope

- Following playbook upstream after the copy (trysm-standalone-1).
- Moving this repository's `docs/playbook/` (trysm-standalone-4).
- Changing what a copied skill, hook or rule does, beyond the changes above.
- Hooks that detect `playbook@playbook` (trysm-standalone-5).
- macOS: trysm ships for Linux only (trysm-launch-45).

## Technology and skills

No new technology: the plugin generator, the skill registry and the CI of this repository are used as they are. From the documentation of Claude Code, read on 2026-12-19 through an agent (not run): `userConfig` is a field of `plugin.json` that a hook reads as `CLAUDE_PLUGIN_OPTION_<KEY>` (`plugins/manifest-reference.md`); auto-installed dependencies stay until the user runs `claude plugin prune` (`plugins/install.md`), and the docs do not say what happens when a new version drops the field `dependencies`, which U7 checks by running it; both plugins' hooks run in parallel with no de-duplication (`hooks.md`); a skill is invoked as `/<plugin>:<skill>`, so the copies do not clash with playbook's (`skills.md`). License: MIT, so `NOTICE` and `LICENSES/` credit Andres Frei and name the origin tag (U6).

Each copied skill is registered in `skills.registry.yaml` and approved with `trysm skills approve --id <id> --approver agent:<name>`, after reading every file of it (CLAUDE.md). No skill needs to be installed or written.

## Units

Each unit fits one short session, ends with its check passing and is one commit with its `Risk:` trailer. A unit that changes a hook, the manifest or the delivery is read by `reviewer` before it lands (R20).

| # | Unit | Check | State |
|---|---|---|---|
| U1 | The shell layer and the wiki folder. Copy the scripts, `lib.sh` and `rules.md` into the plugin sources, and make them resolve the wiki folder as in trysm-standalone-3 and -4. | `shellcheck` passes; a fixture test runs each script with only `docs/playbook/`, only `docs/trysm/`, neither and both; `check-wiki.sh docs/playbook` on this repository prints the same count of decisions as playbook's own script on the same tree. | Done 2026-12-20: shellcheck (0.10.0, warnings) passes; `engine/plugingen/shell_layer_test.go` runs `wiki-dir.sh`, `check-wiki.sh` and `startup-context.sh` over six layouts (only `docs/playbook/`, only `docs/trysm/`, neither, both, and a folder with no README); both scripts print the same 346 decisions on this tree, before the two decisions below (trysm-standalone-9, -10). |
| U2 | The hooks. Copy `session-start`, `adopt`, `ask` (13 entries, not the 11 this row first said), `commit-check` (2) and `capture` into the plugin's `hooks.json`, with the `userConfig` keys they read. | `session-baseline hooks` lists each of them; each passes playbook's own suite of hooks with its names changed to trysm's, the same cases that pass on playbook's hooks (trysm-standalone-12); `plugin-generate --check` and `claude plugin validate` pass. | Done 2026-12-20: `session-baseline hooks` lists the 13 `ask.sh`, the 2 `commit-check.sh`, `capture.sh`, `session-start.sh` and `adopt.sh`; `engine/plugingen/testdata/hooks_test.sh` is playbook's suite with its names changed, and it passes with the same 330 cases on playbook's hooks and on ours (trysm-standalone-12); new Go tests run it, run the three wiki-reading hooks over the six layouts of U1, and pin the entries of `hooks.json`; `plugin-generate --check` and `claude plugin validate` (2.1.352, plugin and marketplace) pass; `reviewer` read it with no CRITICAL, and the manifest gained `engines` from its read (trysm-standalone-13). |
| U3 | The skills `define` and `close`. | `skills validate` passes; a test finds no `playbook` in either skill except in the credit; each skill was read in full before its approval. | Done 2026-12-20: `skills validate` passes (24 skills approved by `agent:claude`); `engine/plugingen/skills_copied_test.go` finds `playbook` in neither skill, nor in its `references/steps.md`, but in the one credit line, runs the command each skill gives for the wiki folder over the six layouts of U1, and checks the plugin's copy launches `trysm:reviewer`; the steps of each skill are identical to upstream's but for `<wiki>`, checked by a diff; the lint made the skills carry their steps in `references/steps.md` (trysm-standalone-14, -15). |
| U4 | The skills `audit` and `audit-learning`, and the agent `auditor`. | Same as U3, and the agent is listed as `trysm:auditor`. | Done 2026-12-20: `skills validate` passes (26 skills approved, `agent:claude`); `engine/plugingen/skills_copied_test.go` now covers the four skills and the agent, finds `playbook` only in the credit line of each (`audit` also in `references/first-run.md`), runs the wiki-folder command of each over the six layouts of U1, and checks the plugin's copy of `audit` ties `auditor` to `trysm:auditor`; the text of each skill is upstream's but for the wiki folder, the plugin name, the descriptions (over the 250-rune bound) and the steps moved to `references/`, checked by a word diff; `plugin-generate --check` and the engine suite pass (trysm-standalone-16, -17). No `reviewer` read: no hook, plugin manifest or delivery changed. |
| U5 | The skills `permissions`, `presets`, `release`, `suggest` and `update`. | Same as U3; a test pins that `update` names `trysm@` and that `suggest` takes its repository from `plugin.json`. | Pending |
| U6 | The manifest, the references and the credit. Drop the dependency and the allowlist (`userConfig` came in U2, with the hooks that read it), rename `playbook:` in trysm's own skills, hooks and docs, credit Andres Frei in `NOTICE` and `LICENSES/`, and write the notice for users who still have playbook in the README and `docs/reference.md`. | A search of the whole tree for `playbook@playbook`, `/playbook:` and `playbook:builder`, leaving out the history in `edd/`, `docs/playbook/works/`, `docs/architecture/adr-*`, `docs/architecture/role-design/`, `tools/review-bench/` and `CHANGELOG.md`, finds only the credit and the notice; `claude plugin validate` passes on the plugin and the marketplace; the docs tests pass. | Pending |
| U7 | Acceptance in a clean environment: `acceptance.sh` and `acceptance.yml` install `trysm@trysm` with a `HOME` and a `CLAUDE_CONFIG_DIR` of their own and no playbook marketplace. | `claude plugin list` shows no playbook; the nine skills are listed as `trysm:*`; the session start prints the rules once; `git push` gets the question; the cycle define, build and close runs with `trysm:define` and `trysm:close`; an install that held `playbook@playbook` and updates to this version keeps it until `claude plugin prune`, and the result is written here; the acceptance job is green on the pull request. | Pending |
| U8 | Delivery and the owner's instance. After the owner's merge and the release, remove `playbook@playbook` from `~/.claude-instances/playbook` (the owner's yes at that moment, trysm-standalone-6). | `claude plugin list` in that instance shows no playbook; `/trysm:define` and `/trysm:close` run on a small change of this repository; the rules print once. | Pending |

## Left open

- U3: `trysm apply` from a clone, where the plugin is not enabled, deploys `define` and `close` to `~/.claude/skills`, and `${CLAUDE_PLUGIN_ROOT}` is not set there, so the command that reads the wiki folder and `check-wiki.sh` fail. Playbook never had this case, since it shipped only as a plugin. Not changed in U3; to decide with U6 or in the acceptance of U7, whether the carried skills are left out of a deploy where the plugin is not enabled.
- U2, `commit-check.sh`: a project with a `docs/trysm/` or `docs/playbook/` folder that holds no `README.md` has its commit denied when a file there changes, since the check of the wiki fails on the missing README. Upstream does the same for `docs/playbook/`; the new name widens it to a folder that a project may use for other things. Not changed, since a hook keeps doing what it did (reviewer of U2, INFO).

## Done when

A user with only `trysm@trysm` installed runs every copied skill as `/trysm:<skill>`, gets the rules at session start and the question before a push, a pull request, a merge or a release, and `claude plugin list` shows no playbook; and the owner's own instance works the same way.

Delivery: one branch `feat/trysm-standalone` and one pull request for the whole work, one unit per commit, a merge commit to `main` with CI green (trysm-standalone-7; it differs from `technology.md` `Delivery default`).
