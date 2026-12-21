# Replay of U2: the wiki explorer of `audit`, before and after

Measured on 2026-12-21. The text of U2 is commit `19436891` (`agents/auditor.md`, step 2 of `skills/audit/references/steps.md`, the plugin copy and a test). The explorer read the tree of `5795bbf9`, the same checkout for the four runs. The check is the one of U2 in `spec.md`: the mean of the 2 new runs is lower than the mean of the 2 old in calls and in context read, and every finding of the old returns is in a new return or its quote is not at its file and line.

Result: the check passes as written, on very small runs. Read "What could not be verified" before it is used as evidence of a cut.

## What ran

- **Old text** is `plugins/trysm/` of `5795bbf9` (the text before the unit). **New text** is a frozen copy of `plugins/trysm/` made after `plugin-generate` at `19436891`. The two folders differ in two files only: `agents/auditor.md` and `skills/audit/references/steps.md`.
- **The brief** is the same for the four runs except for what the text adds. One script cut it from the `steps.md` of the plugin of the run: the part and the wiki folder (`docs/playbook`), the findings form of step 2 (the text after "in this form:"), what step 2 says every brief also says (only in the new text, one sentence: read the files of the part with one command that prints several of them with `file:line:` prefixes, and send independent calls in one message), and the explorer steps 1 to 3 of the Wiki part with `${CLAUDE_PLUGIN_ROOT}` set to the plugin's path and `<wiki>` to `docs/playbook`. The old brief is 1,355 bytes and the new 1,491.
- **Command** of each run, from the worktree of `5795bbf9` under the scratchpad (outside the owner's home): `env -u CLAUDE_CONFIG_DIR HOME=~/peer-benchmark/home/trysm-productivity-u2-<run> ENABLE_CLAUDEAI_MCP_SERVERS=false GIT_SSH_COMMAND=false timeout 3300 <claude 2.1.352> -p --plugin-dir <plugin> --agent trysm:auditor --model claude-sonnet-5-5 --allowed-tools "Read,Glob,Grep,Bash" --output-format json < brief`. No permission bypass. `--agent` resolved the plugin agent: its body is in the log of each run. The `claude` of the owner's `PATH` is a wrapper that runs `$HOME/.local/bin/claude`, which an isolated HOME does not have, so the binary of version 2.1.352 was called directly, as `run-task.py` does with `CLAUDE_BIN`.
- **Homes**: one for each run, with only the owner's `.credentials.json` (mode 600) copied. The four runs went in two pairs, old1 with new1 and old2 with new2, each pair at the same time.
- **What loaded**, read from the log of each run: Claude Code 2.1.352, cwd the worktree, two SessionStart hooks of the plugin (`ask-first.md` check and `session-start.sh`), the agent body of its plugin (the text "Make few calls" is in the 2 new logs and in none of the 2 old). Nothing of the owner's `CLAUDE.md` is in any of the four logs (0 matches for two of its lines). The `CLAUDE.md` of the repository and its rules did not load as instructions: its text is in a log only as the result of a tool call in old2 and new2, where the explorer read the file. The first call of each run read 8,753 tokens (both old) and 8,969 (both new): the 216 tokens of difference are the new text, which every later call carries.
- The worktree had no change after the runs (`git status --short` printed 0 lines). All four runs ended with `success`, exit 0, in 19 to 28 seconds.

## The four runs

Counted from the log of each run with `telemetry report --json --claude-root <home>/.claude/projects` (built from `telemetry/` into the scratchpad). A call is one assistant message, the last one with the answer included. Context read is input plus cache read plus cache write. The tool uses are counted by hand from the names of the tool blocks of each log (`telemetry` does not print them); one call can hold several.

| Run | Text | Calls | Input | Cache read | Cache write | Context read | Output | Tool uses |
|---|---|---|---|---|---|---|---|---|
| old1 | old | 5 | 10 | 69,268 | 16,673 | 85,951 | 3,381 | 7: Bash 4, Read 3 |
| old2 | old | 6 | 12 | 104,214 | 19,175 | 123,401 | 3,501 | 8: Bash 5, Read 3 |
| new1 | new | 5 | 10 | 59,752 | 16,679 | 76,441 | 2,346 | 6: Bash 5, Glob 1 |
| new2 | new | 5 | 10 | 70,177 | 16,906 | 87,093 | 2,727 | 5: Bash 4, Glob 1 |

| Mean of 2 | Calls | Context read | Tool uses |
|---|---|---|---|
| old | 5.5 | 104,676 | 7.5 |
| new | 5.0 | 81,767 | 5.5 |
| new against old | -0.5 (-9%) | -22,909 (-21.9%) | -2.0 |

Both means are lower, so that part of the check passes. How the files were read: the old runs read 3 files with `Read` and ran `find`, `ls`, `cat` or `grep` as their commands (first words of the Bash commands: old1 `sh`, `find`, `ls`, `grep`; old2 `sh`, `find`, `cat`, `cd` twice); the new runs read no file with `Read`, listed once with `Glob`, and each ran the `awk` form with `FILENAME` and `FNR` once (new1: `sh`, `ls`, `cd`, `find`, `grep`; new2: `sh`, `cd`, `grep` twice).

## Findings

An old return holds two findings, both in old1; old2 returned "No findings". New1 holds both; new2 returned "No findings" and names the second one as left unchecked.

| # | Finding of the old returns, by its quote | Old | New | Verdict |
|---|---|---|---|---|
| F1 | "`product.md:7` and `skills.md:17` say the plugin ships "nine skills". `plugins/trysm/skills` holds 28 entries, counting `_shared`. `product.md:19` also says the plugin ships `procedure-learning`, a tenth skill outside that list of nine." Marked inferred, "not read as a contradiction". | old1 | new1 (its finding 4: `product.md:7`, `skills.md:17`, `product.md:19`, 28 skill folders, marked inferred). new2 does not report it: it says the plugin carries the 9 skills of `product.md:7` "among 28 skill folders". | Passes: in new1. |
| F2 | "`README.md:20` says "Contradictions: 2, 2". I did not trace what those two contradictions are." | old1 | new1 (its finding 5: `docs/playbook/README.md:20`, the line does not say what the two contradictions are). new2 says it "could not check the "Contradictions: 2, 2" count at `README.md:20`" and left it unchecked. | Passes: in new1. |

Neither finding is missing from both new returns, so the hand read is not needed to pass them. It was done anyway on the worktree of `5795bbf9`: `docs/playbook/README.md:20` reads "Last audit: 2026-12-21, after work trysm-standalone. Contradictions: 2, 2."; `skills.md:17` has "nine skills"; `product.md:7` names nine skills; `product.md:19` names `procedure-learning`. Both findings are real quotes at those lines.

Not findings: the four returns all say that `CLAUDE.md` has no `Checks` line and that `technology.md` covers it, and that no definition is missing.

## Checks of the unit, at `19436891`

- `go test ./...` in `engine/` at `19436891`: 72 packages `ok` and 1 `FAIL`, `engine/skills`, test `TestRegistryLockE2E_ValidateLeavesTheRealTreeUntouched`: `[APPROVAL_STALE] audit`, the record of `skills/audit/.approval.json` was stale because the skill changed. The same test passes at `5795bbf9`. The main session then read the three files of the skill, ran `trysm skills approve --id audit --approver agent:claude` (commit `56fe38af`) and ran the suite again: 73 packages `ok`, none failed.
- `plugin-generate --check`: `OK (plugins/trysm matches its sources)`.
- The new tests, `TestTheAuditExplorerKeepsWhatItReadsAndReturns` (passed before the text) and `TestTheAuditExplorerReadsInBatches` (failed before it, passes now), and `go vet ./plugingen/` pass; gofmt of Go 1.21 over `engine/` prints nothing.

## What could not be verified

- **The runs are short.** Each made 5 or 6 calls and read 76k to 123k tokens in all, against the 13 to 41 calls of the 15 explorers of the five audits, whose context grew to 80k to 223k at the last call (`spec.md`, U2). The difference of the means in calls is one call in one run, and the ranges overlap: the highest new run (87,093) is above the lowest old one (85,951). Two runs of each cannot tell this cut from the spread between runs. U4 is the measure over real runs.
- The explorer ran as the main thread of `claude -p --agent`, not as a subagent that the main session launches with the Agent tool, so its system prompt is not the one of a real explorer and `omitClaudeMd` was not exercised. The brief is a reconstruction by script of what the main session writes, not one that a session wrote.
- Only the wiki part was replayed, not setup or tools, which run `claude -p` and `gh`.
- The owner's hook that denies `cat`, `sed`, `grep`, `find` and `ls` as commands is in the owner's `~/.claude`, not in the isolated homes, so the old runs used some of them freely. What that hook does to the explorers of a real audit was not measured.
- The model was `claude-sonnet-5-5` for the four runs; the model of the explorers of the audits is the one of their session, which the logs of the baseline were not read for.
- Findings vary between runs of the same text (old1 returned two, old2 none); a finding that a run does not return can be chance, and this replay cannot tell how often.
- Cost in money is not counted (trysm-efficiency-2); the numbers are tokens.

The scripts and the raw outputs of the runs are in the scratchpad of the session, `/tmp/claude-1000/s/390528500845/scratchpad/u2/` (`make-brief.py`, `run.sh`, `count.py`, `<run>.txt`, `<run>.json`, `counts.json`), and are not committed; the logs of the runs are in `~/peer-benchmark/home/trysm-productivity-u2-<run>/.claude/projects`.
