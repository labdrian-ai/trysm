# Baseline of U1: reviewer and verifier, with the agent files of today and with the two fields

Measured on 2026-12-23 with Claude Code 2.1.357, 12 sessions. `old` is the agent file of today; `new` adds `effort: medium` and `omitClaudeMd: true`.

Result: both roles meet the numbers of "Done when", so U2 writes `omitClaudeMd` in both. The first call is 6,811 tokens smaller in each role, the mean total context is lower, and the confirmed finding or the verdict comes back in 3 of 3 runs on each side. Read "What the numbers do not say" before the totals are used: the two fields changed together.

## The runs

Context is input plus cache read plus cache creation, counted once for each API call of the agent. All runs were `claude-opus-5-6`, and the hook read one effort level in every tool call of a run.

| Run | Effort | First call | Calls | Total context | Output | Denied commands | Confirmed finding or verdict |
|---|---|---|---|---|---|---|---|
| reviewer old 1 | xhigh | 12,501 | 13 | 1,330,404 | 19,582 | 0 | yes (F5, WARNING) |
| reviewer old 2 | xhigh | 12,501 | 12 | 1,342,991 | 23,553 | 0 | yes (F5, SUGGESTION) |
| reviewer old 3 | xhigh | 12,501 | 11 | 1,139,248 | 20,986 | 0 | yes (F6, SUGGESTION) |
| reviewer new 1 | medium | 5,690 | 7 | 448,855 | 10,271 | 0 | yes (F4, SUGGESTION) |
| reviewer new 2 | medium | 5,690 | 8 | 590,225 | 11,153 | 0 | yes (F5, SUGGESTION) |
| reviewer new 3 | medium | 5,690 | 6 | 359,936 | 8,259 | 0 | yes (F4, SUGGESTION) |
| verifier old 1 | xhigh | 13,863 | 5 | 157,019 | 5,320 | 1 | yes |
| verifier old 2 | xhigh | 13,863 | 5 | 167,953 | 3,449 | 0 | yes |
| verifier old 3 | xhigh | 13,863 | 5 | 161,807 | 4,170 | 0 | yes |
| verifier new 1 | medium | 7,052 | 5 | 80,532 | 2,838 | 2 | yes |
| verifier new 2 | medium | 7,052 | 5 | 111,403 | 3,246 | 2 | yes |
| verifier new 3 | medium | 7,052 | 5 | 84,501 | 2,789 | 2 | yes |

| Mean of 3 | First call | Calls | Total context |
|---|---|---|---|
| reviewer, old to new | 12,501 to 5,690 | 12 to 7 | 1,270,881 to 466,339 |
| verifier, old to new | 13,863 to 7,052 | 5 to 5 | 162,260 to 92,145 |

For the reviewer, "yes" is a finding that says `hasFeatureDocument` counts a document it cannot read, such as a symbolic link, as no document. For the verifier it is F1 `reproduced` on head and `not-reproduced` on base, the stored verdict.

## What the numbers do not say

- **Which field did it.** The first call shows `omitClaudeMd` alone, since effort does not change what is sent. The lower totals, calls and output mix both fields. In a session at the default level, where these roles already run at `medium`, expect less than the totals above.
- **The reviewer reported fewer findings at `medium`.** 8, 8 and 10 with the old file, 5, 7 and 6 with the new; warnings 5, 4 and 5 against 3, 4 and 3. One warning, that a closed or abandoned workflow leaves no way to start a new chain, is in two old runs (1 and 2) and in no new one. No one verified these further findings, and the runs do not say whether the effort or the missing rules caused the drop.
- **The denied commands are the known cost of the verifier.** Without the owner's rule it tried `cat`, `ls` or `grep` twice in each run, and the owner's hook denied it. The number of calls stayed at 5 and the total stayed lower.
- **Three runs** show a large loss, not a small one.

## What ran

- **Candidate**: commit `f3c774ec` on `747e3231` (8 paths, 20,466 bytes). Two stored reviews of it, `edd/review-results/labdrian-orchestrator-opencode/f3c774ecd4b1-3.json` and `-4.json`, hold the finding as their F1, and both verdicts say `reproduced`.
- **Reviewer brief**: base, head, `diff_sha256`, the worktree, the 8 paths, the purpose of the commit, `Risk: 3`, and the rows `risk-line` and `recall`. The diff was the file `candidate.diff` in the worktree, not text in the prompt.
- **Verifier brief**: the two worktrees, the checks `go test ./cmd -run 'TestRolesAppend|TestWorkflowOpenStillWrites'` and `go vet ./cmd ./roles`, and F1 with the steps to reproduce it in scratch folders.
- **Plugin**: two copies of `plugins/trysm/` of `c7eec0e2`, which differ only in the two lines added after `model: opus` in `agents/reviewer.md` and `agents/verifier.md`. Both have one more hook on `PreToolUse` and `SubagentStop`, which writes `agent_type` and `effort.level` to a log.
- **Command**, from this repository, with the variables of the parent session unset: `claude -p --plugin-dir <copy> --model opus --effort xhigh --add-dir <head worktree> --add-dir <base worktree> --allowed-tools "Agent,Read,Grep,Glob,Bash" --output-format stream-json --verbose`. The prompt tells the session to launch the agent once with the brief, copied without a change.
- **Home**: the owner's, because the `CLAUDE.md` files and the shell hook are what is measured (lighter-role-agents-3). `MEMORYCARD_DB` named a copy of the store.
- **Checked in every run**: the agent got the brief byte for byte; the text of the `CLAUDE.md` files is in the transcript of each old run and of no new one; the plugin of the session was the copy. After the runs this repository and the base worktree had no change, and the head worktree only `candidate.diff`.
- **Source of the numbers**: `~/.claude/projects/<project>/<session>/subagents/agent-*.jsonl` and the log of the hook. The scripts were throwaway and are not committed.
