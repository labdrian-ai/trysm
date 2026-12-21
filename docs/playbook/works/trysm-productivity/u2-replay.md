# Replay of U2: the wiki explorer of `audit`, before and after

Measured on 2026-12-21. The text of U2 is commit `19436891` (`agents/auditor.md`, step 2 of `skills/audit/references/steps.md`, the plugin copy and a test). The explorer read the tree of `5795bbf9`, the same checkout for the four runs. The check is the one of U2 in `spec.md`: the mean of the 2 new runs is lower than the mean of the 2 old in calls and in context read, and every finding of the old returns is in a new return or its quote is not at its file and line.

Result for the text of `19436891`: the check passes as written, on very small runs. Read "What could not be verified" before it is used as evidence of a cut.

Fix round 1 of U2 changed the line of `agents/auditor.md` (commit `fc611a79`, see "Text after fix round 1"). The check was measured again on that final text, with two more runs. Result for the text of `fc611a79`: the check does not hold, in calls, in context read and in the findings. The text was not revised again; the numbers are below.

Decision trysm-productivity-16 then set 6 runs of the old text against 6 of the final text (`fc611a79`), and the section "The 6 against 6" at the end holds that measurement. Result: the means of the 6 final runs are lower than the means of the 6 old in calls and in context read, but one finding of the old returns (the count of nine skills against 28 skill folders) is in no final return and its quote is at its lines, so the check does not hold. The runs above (`new1`, `new2`) are left out of that measurement.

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

## The 6 against 6 (decision trysm-productivity-16)

Measured on 2026-12-21, at `ab4bfe7f` of `feat/trysm-productivity`, with no text and no code changed. The check of decision -16: it holds when both (1) the mean of the 6 final runs is lower than the mean of the 6 old runs in calls and in context read, and (2) every finding listed in any of the 6 old returns is in some of the 6 final returns, or its quote is not at its file and line in the worktree of `5795bbf9` when read by hand. If it does not hold, U2 closes as not met, with the numbers (decision -16).

**Result: the check does not hold.** Part (1) holds: both means of the final runs are lower. Part (2) does not hold: finding F1 of old1 is in no final return, and its quote is at its lines. No run was chosen or dropped; the 12 runs below are the 12 counted.

### What ran

- **Old text**: `plugins/trysm/` of `5795bbf9`, the worktree under the scratchpad (`repo/`, HEAD `5795bbf9`, clean). **Final text**: the frozen copy `new-plugin-fix`. The runs of the text of `19436891` (`new1`, `new2`) were not run again and are in no mean, median or range below.
- **Already made, not run again**: old1, old2 (18:29:54Z and 18:31:18Z) and fix1, fix2 (18:40:58Z). **Made for this measurement**: old3, old4, fix3, fix4 together at 19:03:06Z, and old5, old6, fix5, fix6 together at 19:03:42Z, so that each batch held two runs of each text and neither text ran only in one period. Eight runs were made and none was run again.
- **Command, flags, model, cwd and environment**: the same `run.sh` as the earlier runs (`env -u CLAUDE_CONFIG_DIR HOME=~/peer-benchmark/home/trysm-productivity-u2-<run> ENABLE_CLAUDEAI_MCP_SERVERS=false GIT_SSH_COMMAND=false timeout 3300 <claude 2.1.352> -p --plugin-dir <plugin> --agent trysm:auditor --model claude-sonnet-5-5 --allowed-tools "Read,Glob,Grep,Bash" --output-format json < brief`, from the worktree of `5795bbf9`). What differs from the earlier runs: four runs went at the same time instead of two (a small launcher, `batch.sh`, started `run.sh` for each name in the background and waited), and each home was made by `install -d -m 700 <home>/.claude` and `install -m 600` of the owner's `~/.claude/.credentials.json` into it, nothing else copied. Old runs use `repo/plugins/trysm` and `brief-old.txt` (1,355 bytes); final runs use `new-plugin-fix` and `brief-fix.txt` (1,495 bytes).
- **How `new-plugin-fix` was checked against `plugins/trysm` at `fc611a79`**: `git archive fc611a79 plugins/trysm`, extracted into a new folder, then `diff -r` of it against `new-plugin-fix` printed nothing and exited 0; both hold 106 files; the SHA-256 of the sorted list of file hashes is `b2a93c7105fb72075f96d7e7755645e105bce8208dbfbab617a668569b2e5b07` for both; the tree id of `fc611a79:plugins/trysm` is `0fbb1858f41e524c9b7facdbd561bae33f6b28df`. `git diff --stat fc611a79 HEAD -- plugins/trysm` prints nothing, so the final text is also the text at `ab4bfe7f`. `diff -rq` of `repo/plugins/trysm` against `new-plugin-fix` lists two files, `agents/auditor.md` and `skills/audit/references/steps.md`, the two files that `git diff --stat 5795bbf9 fc611a79 -- plugins/trysm` lists. `make-brief.py` over each plugin makes a brief that is byte-identical (`cmp`) to the stored `brief-old.txt` and `brief-fix.txt`.

### The 12 runs

Counted as for the earlier runs: `telemetry report --json --claude-root <home>/.claude/projects` for the calls, input, cache read, cache write, context read (input plus cache read plus cache write) and output; the tool uses by tool name from the log of the run (names only, one for each distinct tool block). `count-6v6.py` wrote `counts-6v6.json`; `counts.json` and `counts-fix.json` were not overwritten, and the four runs already made give the same numbers as in the tables above.

| Run | Text | Made | Calls | Input | Cache read | Cache write | Context read | Output | Tool uses |
|---|---|---|---|---|---|---|---|---|---|
| old1 | old | already made | 5 | 10 | 69,268 | 16,673 | 85,951 | 3,381 | 7: Bash 4, Read 3 |
| old2 | old | already made | 6 | 12 | 104,214 | 19,175 | 123,401 | 3,501 | 8: Bash 5, Read 3 |
| old3 | old | this measurement | 6 | 12 | 104,870 | 20,409 | 125,291 | 4,082 | 9: Bash 6, Read 3 |
| old4 | old | this measurement | 6 | 12 | 104,155 | 21,931 | 126,098 | 3,806 | 8: Bash 5, Read 3 |
| old5 | old | this measurement | 5 | 10 | 84,677 | 6,734 | 91,421 | 2,844 | 7: Bash 4, Read 3 |
| old6 | old | this measurement | 6 | 12 | 109,882 | 10,361 | 120,255 | 3,467 | 8: Bash 5, Read 3 |
| fix1 | final | already made | 5 | 10 | 67,532 | 20,177 | 87,719 | 2,275 | 6: Bash 3, Glob 2, Grep 1 |
| fix2 | final | already made | 7 | 14 | 118,105 | 25,383 | 143,502 | 3,158 | 8: Bash 6, Glob 2 |
| fix3 | final | this measurement | 5 | 10 | 65,842 | 12,128 | 77,980 | 2,150 | 5: Bash 4, Glob 1 |
| fix4 | final | this measurement | 5 | 10 | 72,039 | 12,709 | 84,758 | 2,534 | 6: Bash 4, Glob 2 |
| fix5 | final | this measurement | 5 | 10 | 85,001 | 2,559 | 87,570 | 2,224 | 6: Bash 4, Glob 2 |
| fix6 | final | this measurement | 6 | 12 | 92,193 | 16,911 | 109,116 | 2,727 | 6: Bash 5, Glob 1 |

Means, medians and ranges of the 6 runs of each text (the check is the means; the rest is information):

| Measure | Old mean | Final mean | Final against old | Old median | Final median | Old min to max | Final min to max |
|---|---|---|---|---|---|---|---|
| Calls | 5.67 | 5.50 | -0.17 (-2.9%) | 6 | 5 | 5 to 6 | 5 to 7 |
| Context read | 112,069.5 | 98,440.8 | -13,628.7 (-12.2%) | 121,828 | 87,644.5 | 85,951 to 126,098 | 77,980 to 143,502 |
| Tool uses | 7.83 | 6.17 | -1.67 | 8 | 6 | 7 to 9 | 5 to 8 |
| Output | 3,513.5 | 2,511.3 | -1,002.2 | 3,484 | 2,404.5 | 2,844 to 4,082 | 2,150 to 3,158 |

Part (1): the mean of the final runs is lower in calls (5.50 against 5.67) and in context read (98,440.8 against 112,069.5), so **part (1) holds**.

### What each run did and how it ended

| Run | Exit, subtype | Returned | First call read | "Make few calls" in log | "if its output is cut" in log | Seconds |
|---|---|---|---|---|---|---|
| old1 | 0, success | 2,569 chars | 8,753 | no | no | 26 |
| old2 | 0, success | 2,016 chars | 8,753 | no | no | 28 |
| old3 | 0, success | 2,647 chars | 8,753 | no | no | 31 |
| old4 | 0, success | 2,461 chars | 8,753 | no | no | 29 |
| old5 | 0, success | 1,851 chars | 8,753 | no | no | 21 |
| old6 | 0, success | 2,266 chars | 8,753 | no | no | 28 |
| fix1 | 0, success | 1,515 chars | 9,035 | yes | yes | 18 |
| fix2 | 0, success | 1,962 chars | 9,035 | yes | yes | 26 |
| fix3 | 0, success | 1,455 chars | 9,035 | yes | yes | 19 |
| fix4 | 0, success | 1,735 chars | 9,035 | yes | yes | 20 |
| fix5 | 0, success | 1,781 chars | 9,035 | yes | yes | 18 |
| fix6 | 0, success | 1,957 chars | 9,035 | yes | yes | 22 |

- **Ended**: all 12 ended with exit 0 and `success`, `is_error` false, no permission denial, nothing on stderr (0 bytes in each `.err` and `.extract.err`), one log file each, and an answer. None failed, none was cut off, none returned nothing; none was run again or replaced.
- **Worktree**: `git status --short` in the worktree of `5795bbf9` printed nothing after the batch of old3, old4, fix3, fix4, after the batch of old5, old6, fix5, fix6, and again before this record (checked for each batch and not after each single run). Its HEAD is `5795bbf9`.
- **Own text in the log**: "Make few calls" is in the log of the 6 final runs and in none of the 6 old; "if its output is cut" and "escaping the special characters" are in the 6 final logs and in none of the 6 old. The first call of each run read 8,753 tokens in the 6 old runs and 9,035 in the 6 final runs: the 282 tokens of difference are the final text, which every later call carries.
- **Nothing of the owner's `CLAUDE.md` loaded**: 0 matches in the 12 logs for two of its lines. Claude Code 2.1.352 in the 12 logs.
- **How the files were read** (counts of tool uses, no command printed): each of the 6 old runs read 3 files with `Read` and ran no command with `FNR`; each of the 6 final runs read no file with `Read`, listed with `Glob` once or twice, and ran the `awk` form with `FILENAME` and `FNR` once (twice in fix4). Fix1 also made one `Grep` call. So the text did change how the explorer reads. The calls did not change by much: see "What the numbers show".

### Findings

How the returns were classified: a finding is an item that the return lists as a finding or as an inconsistency, with a quote, file and line. What a return says it did not check is not a finding, with one exception: finding F2 of old1 is such a sentence, and the earlier record of this file already counted it as a finding of old1, so it is kept as one. Matched by file and line and by claim, not by wording.

The six old returns hold two findings, both in old1: old2, old3, old4, old5 and old6 returned "No findings" (old3 also names `README.md:20` as unchecked). The six final returns list none ("Findings: none" in fix1, "No findings" in fix2, fix3 and fix5, "No findings otherwise" in fix4, "no contradictions found" in fix6).

| # | Finding of the old returns, by its quote, file and line | Old runs | Final runs | Verdict |
|---|---|---|---|---|
| F1 | "`product.md:7` and `skills.md:17` say the plugin ships "nine skills". `plugins/trysm/skills` holds 28 entries, counting `_shared`. `product.md:19` also says the plugin ships `procedure-learning`, a tenth skill outside that list of nine." Marked "inferred and not read as a contradiction". | old1 | None. Fix2, fix3 and fix4 say that the nine skills named in `product.md` are in `plugins/trysm/skills`, as a match (fix2 adds that `procedure-learning` ships in the plugin); fix1, fix5 and fix6 do not mention the skills. | **Does not hold**: in no final return, and the quote is at its lines (read by hand, below). |
| F2 | "`README.md:20` says "Contradictions: 2, 2". I did not trace what those two contradictions are." | old1 as a finding; old3 as an unchecked note, under "no findings" | fix3 ("I did not check `Contradictions: 2, 2` in `README.md:20`"); fix5 ("I did not re-check the "Contradictions: 2, 2" count in the README's "Last audit" line", no line number). Not in fix1, fix2, fix4, fix6. | Holds by claim and line: fix3 names the same file, line and claim in the same form as old1's own sentence, and fix5 the same quote. It is not listed as a finding in either, so a reading that asks for a listed finding makes F2 not hold too; the quote is at `README.md:20` (read by hand). The check does not depend on this reading, because F1 does not hold. |

Read by hand on 2026-12-21 in the worktree of `5795bbf9` (HEAD `5795bbf9`, clean): `docs/playbook/README.md:20` reads "Last audit: 2026-12-21, after work trysm-standalone. Contradictions: 2, 2."; `docs/playbook/product.md:7` lists nine skills (`define`, `close`, `audit`, `audit-learning`, `permissions`, `presets`, `release`, `suggest`, `update`); `docs/playbook/skills.md:17` has "nine skills"; `docs/playbook/product.md:19` says "the plugin ships the skill `procedure-learning`"; `ls plugins/trysm/skills | wc -l` prints 28. Both quotes are real at their file and line.

**Part (2) does not hold**, because of F1.

Findings only in the final returns (information only): none listed as a finding. Items that final returns name as not checked or odd, all outside part (2): fix2 says `README.md` (1,358 bytes by `wc -c`) "looks short for the text I was shown" and that it did not look into the gap (the same note as in the earlier record); fix4 says `technology.md:21` points to `~/peer-benchmark`, which did not resolve because `~` expanded to the isolated home (the line is at `technology.md:21`, read by hand); fix6 says it did not confirm whether `CLAUDE.md` has a `Checks` line because its search printed nothing; fix1 and fix5 name what they did not check (CI jobs, decision ids, benchmark results, product behaviour in `product.md`). The old returns name unchecked items too (old4: whether a skill reads each definition; old5: not every `decisions.md`, no Go tests or CI jobs; old6: the `release.yml` and `publish-release.sh` claims and the CI list of `technology.md:19`).

Runs that returned findings: old 1 of 6 (old1, two findings); final 0 of 6.

### Verdict of the check

The check of decision -16 does not hold: part (1) holds, part (2) does not (F1). By the rule of the decision, U2 closes as not met, with these numbers; this record does not close it.

### What the numbers show and do not show

- **Show**: the final text changes how the explorer reads. All 6 final runs used the `awk` batch command and none used `Read`; all 6 old runs used `Read` three times and none the batch command. The means of the final runs are lower in calls (-0.17, one call in the sum of 6 runs: 33 against 34), context read (-12.2%), tool uses and output.
- **Do not show a cut in calls that is more than one call**: the sum of the calls is 33 for the final runs and 34 for the old, a mean of 5.50 against 5.67. 4 of 6 final runs made 5 calls against 2 of 6 old, but one final run (fix2) made 7 calls, the most of the 12, and the ranges are 5 to 7 and 5 to 6.
- **Do not show a cut in the context of a call**: runs with the same number of calls read about the same. At 5 calls the 2 old runs (old1, old5) read 88,686 on average and the 4 final ones (fix1, fix3, fix4, fix5) 84,507; at 6 calls the 4 old runs read 123,761 and the one final run (fix6) 109,116. The difference of the means comes with a different mix of calls (4 of 6 final runs at 5 calls, 4 of 6 old at 6). The ranges of context read overlap: the highest final run (fix2, 143,502) is above the highest old (126,098) and the lowest final (fix3, 77,980) is below the lowest old (85,951). The standard deviation of context read is 18,306 for the old and 24,427 for the final, larger than the 13,629 between the means.
- **Information only, not part of the check**: an exact permutation test over the 924 ways of splitting the 12 runs into two groups of 6 gives, for the difference of the means, one-sided 0.158 and two-sided 0.316 in context read, and one-sided 0.500 and two-sided 1.0 in calls. On these 12 runs the two texts are not told apart from chance in either measure. The medians are lower for the final runs (5 calls against 6; 87,644.5 against 121,828); the final mean of context read is above its median because of fix2 and fix6, and the old mean is below its median because of old1 and old5. The medians are information and not what the check counts.
- **F1 is one return of one run**: 1 of the 6 old runs returned it and the other 5 did not (old2, old3, old4 and old6 say the nine skills are in the plugin, as a match). If the final text returned it at the same rate of 1 in 6, 6 runs would return it in none about a third of the time ((5/6)^6 = 0.33). The data do not show that the final text removed the finding and do not show that it did not; the check as written counts it as missing.

### What could not be verified

- **Same limits as above**: the runs are short (5 to 7 calls, 78k to 144k read) against the 13 to 41 calls of the real explorers; the explorer ran as the main thread of `claude -p --agent`, not as a subagent with its real system prompt; only the wiki part was replayed; the hook of the owner that denies `cat`, `sed`, `grep`, `find` and `ls` is not in the isolated homes; the model of the real explorers is not the one of the replay; the answer of one run varies from run to run.
- **Period and load**: the four runs already made did not run in mixed batches (old1 and old2 at 18:29 to 18:31 beside new1 and new2, fix1 and fix2 at 18:40 beside each other), and the 8 new ones ran four at a time against two at a time before. Tokens do not depend on the clock and no effect was seen, but whether the load of four at a time changes what an explorer does was not measured. The seconds per run are not comparable between the earlier and the new runs.
- **A judgment in the findings**: F2 is read by claim and line as in fix3 and fix5, against a reading that asks for a listed finding; the check does not change with it.
- **Worktree**: checked after each batch, not after each run.
- **Not run**: the text of `19436891` (left out as the decision says), `go test` in `engine/` or any other test (no text or code changed, and no test pins this file), a review of this record, and any run of the real explorer as a subagent.

Scripts and raw outputs of this measurement, in the scratchpad `/tmp/claude-1000/s/390528500845/scratchpad/u2/` and not committed: `batch.sh`, `run.sh`, `make-brief.py`, `count-6v6.py`, `summary-6v6.py`, `counts-6v6.json`, `summary-6v6.json`, `old3` to `old6` and `fix3` to `fix6` (`<run>.txt`, `<run>.json`, `.started`, `.ended`, `.exit`, `.err`), `brief-old.txt`, `brief-fix.txt`, the frozen copy `new-plugin-fix` and the extraction of `fc611a79` used for the check, `/tmp/claude-1000/s/390528500845/scratchpad/u2-verify-fc/`. The logs of the runs are in `~/peer-benchmark/home/trysm-productivity-u2-<run>/.claude/projects`.
