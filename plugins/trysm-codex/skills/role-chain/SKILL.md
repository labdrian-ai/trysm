---
name: role-chain
description: "Main-session duties of the builder build mode: run a risky unit through the role agents. Trigger: `Build mode: builder` is set and a unit is to be built."
license: MIT
metadata:
  author: labdrian-ai
  version: "2.0"
---

Chain: `builder → [sweeper] → reviewer → verifier`.

Parent: the main session, frontier, medium effort. Tiers: `references/models.md`. Rounds after a review: `references/rounds.md`.

`<plugin>` stands for the folder of the trysm plugin, two folders above the folder of this SKILL.md, whose path Codex gives; write that absolute path in its place in commands. `trysm` in a command is `<plugin>/bin/trysm`: Codex does not put it on the PATH.

## Appends

- `trysm roles append --project P --goal G --chain C --stdin`; `payload_kind`: `progress`, `review-report`, `verify-report`, `close-report`.
- `partial` or `blocked`: record `interrupted` with `resume_reason`.
- Fields: `references/record.json`, a first record. Later: `prev_sha256` is the SHA-256 of the file the last append printed.
- Before the builder: its prompt holds one line `Spec: <wiki>/works/<work>/spec.md, <unit>`; the builder guard refuses a launch that cites no unit of that spec's table. `<wiki>` is the wiki folder of the project: run `sh -c '. "<plugin>/scripts/wiki-dir.sh"; wiki_dir .'` from the project's root to read its path, and use that path wherever `<wiki>` appears.

## Triggers

- Sweeper: on the builder's commit, read the skill `sweeper` at `<plugin>/skills/sweeper/SKILL.md` and follow it.
- Reviewer: add a readability row when docs, public API, messages or help change, a second blind launch (another `model`) when the Risk line names an item.

## Worktrees

- Worktrees: read `references/worktrees.md` before creating or removing one.

## Binding

- `trysm review bind --base B --head H` prints `base`, `head` (full SHAs), `diff_sha256`, `paths`, `worktree`. Send `reviewer` diff (≤150 KB, else one launch per commit; never truncated), those, S# criteria, the project rules to check and row sentences copied verbatim from `references/reviewer-rows.json` (`recall` always). `verifier`: the project rules its commands must follow.
- `trysm review record --feature F --base B --head H` (stdin; `--rows R`) stores `edd/review-results/<feature>/<head12>-<n>.json`; evidence: `review-diff`, `review-result`, `verifier-report`. Exit 2 (the reviewer's contract breaks; `references/review-record.md`): record `interrupted`, `resume_reason: review not run: <reason>`; retry once with another `model`. `review check` recomputes `diff_sha256` and trusts the record only on equality.
- A severe finding blocks only if introduced, activated or worsened and reproduced (`unknown`: on `base` first) by `verifier` or you within 3 calls: `reviewer → builder` (rework), the file as ledger. WARNING: fix before delivery, by `reviewer → builder`, a fix round; SUGGESTION: carry. Else, or for a warning left unfixed, `reviewer → verifier`: the chain ends and `verifier` appends no record.
- Commit what is stored under `edd/`, with `Risk: none`.
- Clear review and a next subtask of the workflow's task: `reviewer → builder`, `payload_kind` `review-report` with that review's evidence, the subtask in the summary.

## Persistence

You persist the sweeper's artifacts; others keep saving.

## Agent names in the plugin

The agents this skill names are `trysm-auditor`, `trysm-builder`, `trysm-reviewer`, `trysm-sweeper`, `trysm-verifier` here. Launch those, not another agent of the same role.
