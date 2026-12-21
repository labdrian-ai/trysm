# Replay of U2: the wiki explorer of `audit`, before and after

Measured on 2026-12-21. The text of U2 is commit `19436891` (`agents/auditor.md`, step 2 of `skills/audit/references/steps.md`, the plugin copy and a test). The explorer read the tree of `5795bbf9`, the same checkout for the four runs. The check is the one of U2 in `spec.md`: the mean of the 2 new runs is lower than the mean of the 2 old in calls and in context read, and every finding of the old returns is in a new return or its quote is not at its file and line.

Result for the text of `19436891`: the check passes as written, on very small runs. Read "What could not be verified" before it is used as evidence of a cut.

Fix round 1 of U2 changed the line of `agents/auditor.md` (commit `fc611a79`, see "Text after fix round 1"). The check was measured again on that final text, with two more runs. Result for the text of `fc611a79`: the check does not hold, in calls, in context read and in the findings. The text was not revised again; the numbers are below.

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

## Text after fix round 1 (`fc611a79`)

Fix round 1 answered four confirmed ids of the two reviews of `19436891` (`19436891c2da-3/F1`, `-3/F2`, `-3/F4` and `19436891c2da-2/F1`), all in the one line of step 2 of `agents/auditor.md`: the command gets only quoted paths that `Glob` or an earlier result listed, never a guessed one; when its output is cut or it ends with an error, the explorer reads what it did not print with the `Read` tool; the search is one `Grep` tool call, not `rg`, with the special characters of a statement that must match as text escaped. `skills/audit/references/steps.md` was not changed, so the brief is the one of the new runs: `make-brief.py` over the frozen copy made a brief of 1,495 bytes against 1,491, and the two briefs are the same once the plugin path is replaced.

- **What ran.** The same `run.sh`, flags, model (`claude-sonnet-5-5`), Claude Code (2.1.352) and cwd (the worktree of `5795bbf9`) as the four runs. The plugin is a new frozen copy of `plugins/trysm/` made after `plugin-generate` at `fc611a79` (`new-plugin-fix`); against the copy of `19436891` (`new-plugin`) it differs in one file, `agents/auditor.md` (`diff -rq`). Homes: `~/peer-benchmark/home/trysm-productivity-u2-fix1` and `-fix2`, each with only the owner's `.credentials.json` (mode 600). The two runs went at the same time, from 18:40:58Z. The four earlier runs were not run again and not touched.
- **What loaded**, read from the log of each run: Claude Code 2.1.352; the new words ("escaping the special characters") and "Make few calls" are in both logs; 0 matches for the owner's `CLAUDE.md` (two of its lines). The first call of each run read 9,035 tokens: 282 more than the old runs (8,753) and 66 more than the new runs (8,969), which every later call carries.
- **How they ended.** Both with `success` and exit 0, in 18 and 26 seconds. Both returned an answer; none failed and none returned nothing. The worktree had no change after the runs (`git status --short` printed 0 lines).

Counted as above (`telemetry report --json`; tool uses by name from the log):

| Run | Text | Calls | Input | Cache read | Cache write | Context read | Output | Tool uses |
|---|---|---|---|---|---|---|---|---|
| fix1 | fix round 1 | 5 | 10 | 67,532 | 20,177 | 87,719 | 2,275 | 6: Bash 3, Glob 2, Grep 1 |
| fix2 | fix round 1 | 7 | 14 | 118,105 | 25,383 | 143,502 | 3,158 | 8: Bash 6, Glob 2 |

| Mean of 2 | Calls | Context read | Tool uses |
|---|---|---|---|
| old | 5.5 | 104,676 | 7.5 |
| new (`19436891`) | 5.0 | 81,767 | 5.5 |
| fix (`fc611a79`) | 6.0 | 115,610.5 | 7.0 |
| fix against old | +0.5 (+9.1%) | +10,934.5 (+10.4%) | -0.5 |

Both means are higher than the old ones, so the part of the check on calls and the part on context read do not hold for this text. Fix2 made 7 calls and read 143,502, the most of the six runs; fix1 made 5 calls and read 87,719, 1,768 above old1.

How the files were read: both runs listed with `Glob` twice and ran the `awk` form with `FILENAME` and `FNR` once, over listed pages, without error and without a cut (the output of the command was 29,654 bytes in fix1 and 20,255 bytes in fix2, no `fatal`, no truncation note in either result). Fix1 gave `awk` `technology.md`, `product.md`, `skills.md` and `CLAUDE.md`; fix2 gave it `product.md`, `technology.md` and `skills.md`. `docs/playbook/` holds four pages, and neither run put `README.md` in that command. Of the other commands, those that name `README.md` are a `wc -c` in both runs and, in fix1 only, `grep -n 'Last audit\|Contradictions' docs/playbook/README.md`, whose result printed line 20 ("Contradictions: 2, 2."). After the `awk`, fix1 ran one `for` loop (`find`, `grep`, `ls`, `wc`) and one `Grep` tool call, and fix2 ran four `Bash` commands with `find`, `ls`, `grep`, `cat -n`, `sed -n` and `wc`; neither used `Read`.

Findings of the old returns, for the two fix returns (fix1 "Findings: none", fix2 "No findings"):

| # | Quote | Fix1 | Fix2 | Verdict |
|---|---|---|---|---|
| F1 | `product.md:7` and `skills.md:17` say "nine skills"; `plugins/trysm/skills` holds 28 entries; `product.md:19` names `procedure-learning` | Not reported. It ran `ls plugins/trysm/skills | wc -l` and `ls plugins/trysm/skills` and returned no finding on it. | Not reported. It says `plugins/trysm` holds the nine skills named in `product.md:7` and that `procedure-learning` ships in the plugin, as matches. | Does not hold: in no fix return, and the quote is at its lines (read by hand). |
| F2 | `README.md:20` "Contradictions: 2, 2." | Not reported, although its `grep` of `README.md` printed line 20 in its own result; the return names `README.md` only for its size (1,358 bytes). | Not reported. It names `README.md` only for its size, and says the size "looks short for the text I was shown" and that it "did not look into the gap". | Does not hold: in no fix return, and the quote is at its line (read by hand). |

Read by hand on 2026-12-21 at the worktree of `5795bbf9` (clean): `docs/playbook/README.md:20` reads "Last audit: 2026-12-21, after work trysm-standalone. Contradictions: 2, 2."; `docs/playbook/skills.md:17` has "nine skills"; `docs/playbook/product.md:7` lists nine skills; `docs/playbook/product.md:19` names `procedure-learning`; `ls plugins/trysm/skills | wc -l` prints 28.

Not findings: both fix returns say that `CLAUDE.md` has no `Checks` line and that `technology.md` covers it. Fix1 says it did not check the claims about CI jobs, decision ids or benchmark results against the code; fix2 says it did not verify the Go 1.26 build in `release.yml` and the 9,000-character limit of `README.md`.

Checks of fix round 1, at `fc611a79`, in `engine/` (the package touched):

- Before any change: `go test ./plugingen/ -count=1` printed `ok  	github.com/labdrian-ai/labdrian-sdd-overlay/engine/plugingen	11.352s`.
- RED, with the pin updated and the text not yet: `go test ./plugingen/ -run 'TestTheAuditExplorer' -count=1` printed `FAIL` for `TestTheAuditExplorerReadsInBatches`, with 8 messages (for each of `agents/auditor.md` and `plugins/trysm/agents/auditor.md`: the three new phrases missing and "names `rg`").
- GREEN, after the text and `plugin-generate`: `go test ./plugingen/ -count=1` printed `ok  	github.com/labdrian-ai/labdrian-sdd-overlay/engine/plugingen	11.186s`; `go vet ./plugingen/` exit 0; the gofmt of Go 1.21 over `./plugingen` printed nothing; `plugin-generate --check` printed `OK (plugins/trysm matches its sources)`.
- Not run: `go test ./...` in `engine/` (only the touched package was run, as the round asked), and any check of whether the approval of the skill `audit` is stale after `fc611a79`.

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

After fix round 1, for the two fix runs:

- Everything above holds for the six runs (same script, model, cwd, worktree and brief), and the fix runs are two more samples of the same size: five to seven calls each.
- The two rules that the fix added for a cut output and for an error of the command were not exercised: in both fix runs the `awk` output printed whole and without an error. What an explorer does when its output is cut, or when a path is missing, was not measured; the text for it is only pinned by the test.
- The spread between runs of one text is larger than the difference between texts: fix1 and fix2 differ by 55,783 tokens of context read and by 2 calls, old1 and old2 by 37,450 and 1. Two runs of each text cannot say whether the +10.4% of the fix over the old is the text or chance. The check as written does not hold on these numbers, and the text was not changed again.
- Why neither fix run put `README.md` in the batch, and why fix1 did not report line 20 that its own `grep` printed, is not known. It was not tested whether the rule that the command gets only listed paths makes an explorer leave a page out.

The scripts and the raw outputs of the runs are in the scratchpad of the session, `/tmp/claude-1000/s/390528500845/scratchpad/u2/` (`make-brief.py`, `run.sh`, `count.py`, `count-fix.py`, `<run>.txt`, `<run>.json`, `counts.json`, `counts-fix.json`, `brief-fix.txt` and the frozen copies `new-plugin` and `new-plugin-fix`), and are not committed; the logs of the runs are in `~/peer-benchmark/home/trysm-productivity-u2-<run>/.claude/projects`.
