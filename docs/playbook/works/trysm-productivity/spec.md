# trysm-productivity

Status: Accepted on 2026-12-21 (trysm-productivity-5; U2 to U4, trysm-productivity-13).

## What and why

The owner asks how trysm can be more productive without losing efficiency (2026-12-21). Productive means more work delivered for the owner's time, efficient means fewer tokens read for each piece of work. Nothing measures either today: `telemetry report` counts the context read by calls, and 89% of the 10.7k calls of 2026-12-09 to 2026-12-21 carry no unit, so the cost of a unit is unknown, and nothing counts what is delivered. The work measures first and cuts after (trysm-efficiency-1, `CLAUDE.md`): U1 is a baseline, and each later unit builds only what its numbers justify.

What the numbers of 2026-12-21 already show, from `telemetry report --claude-root ~/.claude-instances/playbook/projects --project labdrian-sdd-overlay` and `telemetry reviews`:

- The main thread holds 76% of the calls and 1.31B of 1.65B context tokens; the context of a call has a median of 136k and a P90 of 277k.
- Among subagents, `general-purpose` read 193M in 1.13k calls, the reviewers 88.5M and `Explore` (haiku) 6.4M; what the `general-purpose` runs did is not known.
- 1,444 stored review results hold 2,292 findings, 11 of them BLOCKER or CRITICAL; the stored reviews of a commit with a risk item have a main and a blind launch, and what the blind one adds is not known. Most of these results are of November.
- The setup explorer of the audit of 2026-12-21 read about 157k tokens and returned findings about an instance that the session does not load, since `startup-context.sh` reads `~/.claude` and not `CLAUDE_CONFIG_DIR` (audit-2026-12-21-6).

## Decided

- Measures (trysm-productivity-1): units closed per session, context read per closed unit, and the questions the agent asks the owner per unit.
- Guards (trysm-productivity-2): every change of the work holds, against the baseline, the context read per unit and the severe findings (BLOCKER, CRITICAL) and fix rounds per unit. A change that alters how the agent behaves in a session is also measured with the benchmark of `~/peer-benchmark` (peer-benchmark-9).
- Candidate cuts (trysm-productivity-3): the split of work between subagents, the review launches of a commit, and the cost of `audit` and `close`. A cut outside them is out of the work.
- Attribution (trysm-productivity-4): a call is assigned to a unit by what git and the specs already hold; a `Unit:` trailer is added only if that derivation is too rough.

## Accepted with the spec (trysm-productivity-5)

- What is counted (the check of a unit names it, `CLAUDE.md`): a unit is *closed* when its commit of unit is on the work's branch; the calls of a unit are those of every session, main and subagent, between the previous unit commit of the work and its own; context read is input, cache read and cache write tokens of those calls; questions are the calls of `AskUserQuestion` among them (a question asked in plain text is not counted, and the baseline says so); units per session are the units closed inside the span of one session id.
- The improvement is claimed only where a measure of output got better (units closed per session up, or questions per unit down) and both guards hold over the first 5 units closed after the last cut; otherwise the report says there is no improvement.
- The tool is the module `telemetry/` (standard library only, run by hand, not shipped; telemetry-2), and `baseline.md` goes in the work's folder.

## Decided after U1

- First family (trysm-productivity-10): the cost of `audit` and `close`; the review launches and the split of work between subagents are not built (their numbers: at most 79M and 251M, of which 137M are three unit builds that a change would move and not remove).
- Claim for this family (trysm-productivity-11, replaces the claim rule of -5 for it): an improvement is claimed when the context read by a run of `audit` or of `close` (`telemetry skills`) is lower than its baseline, 12.7M and 6.4M, over the first 3 runs of each after the cut, with both guards holding.
- Benchmark (trysm-productivity-13, exception to the last sentence of -2 for this family): the benchmark of `~/peer-benchmark` is not run for U2 and U3, since its tasks t1 to t8 are coding tasks and never call `audit` or `close`; the guard is the severe findings and the fix rounds per unit, and the context per run of U4.
- What the cut is (trysm-productivity-12, agent): fewer calls, not smaller outputs. From the logs of 2026-12-09 to 2026-12-21, the main thread of an `audit` run reads 6.2M (`Bash` 46%, `AskUserQuestion` 27%) and its explorers 6.5M; a `close` run reads 4.7M in the main thread (`Bash` 67%) and 1.7M in its explorers. Each call of these runs carries the whole context of its session, so the lever is the number of calls: explorers that read in batches (U2) and a `close` that waits for CI in one call (U3). Left out: fewer questions (the one-question rule is the owner's, R3) and a wiki explorer that reads only the pages changed since the last audit (it could miss a drift that a code change caused).

## Out of scope

- Money: tokens and time only (trysm-efficiency-2); the logs carry no cost.
- Context hygiene (the clean session per unit, what loads at the start of a session): offered, not chosen as a candidate (trysm-productivity-3).
- Usage data of other people's installs (telemetry-1) and what a copied skill, hook or script does beyond the three candidate families.
- Recording new data before the baseline shows the gap (telemetry-3).

## Technology and skills

No new technology and no skill: the module `telemetry/` and its Go standard library are used as they are (`technology.md`).

## Units

Each unit fits one short session and ends with its check passing. The units after U1 are defined after the baseline, one for each candidate family that its numbers justify, in the order of their gain; a family the numbers do not justify closes without building (trysm-efficiency-10), and the last unit measures the result against the baseline.

| # | Unit | Check | State |
|---|---|---|---|
| U1 | Baseline. `telemetry` assigns each call to a unit by the windows between the unit commits of each work since 2026-12-09, and reports for each unit the three measures. `baseline.md` adds the evidence of the three families: for the subagents, calls and context by type and by unit, plus the categories of a hand-read sample of 20 `general-purpose` runs (counts only, no text); for the reviews, the launches and the findings by severity for each commit with a risk item, and the findings only the blind launch reported; for `audit` and `close`, the context read by each run of the skill, its explorers included. | A test shows that the context of the units plus the unassigned calls equals the total of the report and that no call is assigned twice; the same report run twice over the same logs prints the same numbers; three units picked by hand match their session transcripts; `baseline.md` holds the three measures for each unit of the works since 2026-12-09 and the evidence of each family; `go test` of `telemetry/` passes. | Done 2026-12-21: [baseline.md](baseline.md). 67 units closed since 2026-12-09 in 60 windows of 14 works, 0.74 per session of 90; mean 17.9M of context read and 2.22 questions per unit; 80% of the context of the period is in a window, 14% outside and 6% ambiguous. The commands are `telemetry units`, `skills` and `launches` (`telemetry/README.md`); the rule that closes a unit and assigns a call is decisions 6 to 9. Three units recounted by hand match to the token, and one differs by the call of another work's branch. |
| U2 | Audit explorers read in batches. `agents/auditor.md` and the brief of step 2 in `skills/audit/references/steps.md` tell an explorer to read the files of its part with one command that prints several, and to send independent calls in one message. The cost of an explorer is its calls times its context, which grows with each call: the 5 audits had 15 explorers that made 13 to 41 calls each, nearly all `Bash`, and the context of a call grew from about 5k at the first call to 80k to 223k at the last; the `WIKI` explorer is the dearest, about 16M of the 33M the explorers read. The skill `audit` is approved again (`trysm skills approve`). | Replay on one commit, counted from the logs of each run: the explorer of the `WIKI` part, 6 runs with the text before the unit and 6 with the new text (2 each before trysm-productivity-16); the calls and the context read (input, cache read and cache write) of the explorer of each run are listed; the mean of the new runs is lower than the mean of the old in both; every finding of the old returns, listed by its quote, is in a new return or its quote is not at its file and line when read by hand. `go test ./...` in `engine/` passes. | Closed 2026-12-21, check not met (trysm-productivity-16, -17): [u2-replay.md](u2-replay.md). Built in `19436891` and the fix round `fc611a79`, reviewed (0 CRITICAL), skill `audit` approved again, `go test ./...` in `engine/` passes (73 packages). In 6 runs of each text on `5795bbf9` the new text has the lower means, calls 5.50 against 5.67 and context read 98.4k against 112.1k, but the finding "nine skills" against 28 folders came back in 1 of the 6 old runs and in none of the new, so the second part of the check fails; the means cannot be told from chance (p = 0.32 for context, 1.0 for calls). The text stays and U4 measures it on real runs. |
| U3 | `close` waits for CI in one call and reads in batches. `skills/close/references/steps.md` says to wait for the checks of a pull request with one call that blocks until they end, such as `gh pr checks <n> --watch` (a Bash call stops at 10 minutes, so the unit tries it in the background first and writes the form that works here), to read the files of a step with one command, and to run `check-wiki.sh` once after the last change of the wiki. The 14 runs of `close` made 68 `gh` calls (11.6M of context read, 31 of them right after another `gh` call), 66 calls that read files (8.6M) and 36 of `check-wiki.sh` (5.5M, 2.6 a run). The skill `close` is approved again. | The command the steps name, run by hand on the checks of a pull request that are still running, or on the run of a push to `main` with `gh run watch` when none is open, prints the final state of every check in one call (the output is in the unit's record); the steps name it and say what to do when it stops before the checks end. `go test ./...` in `engine/` passes. | Done 2026-12-21: [u3-ci-watch.md](u3-ci-watch.md). Built in `e0ea9543` and the fix round `8a5cb7f4`, reviewed (0 CRITICAL; the WARNING that is left is carried, see below), skill `close` approved again, `go test ./...` in `engine/` passes (73 packages). The command of step 1 ran live on the running checks of the pull request #859: one call blocked 247 s and printed `exit=0` and the 14 checks `pass`, and the call before it, 2 s after the push, printed `no checks reported`. The form is decision 18. |
| U4 | Measure the cut against the baseline. Waits for real runs, so it is not one session: it starts when the plugin version that holds U2 and U3 is installed in the owner's instance and 3 runs of `audit` and 3 of `close` have started after the install (`trysm update`). | `telemetry skills` prints those runs; for each skill the mean context read per run is set against 12.7M (`audit`) and 6.4M (`close`) with the range of the baseline (audit 7.7M to 18.7M, close 1.0M to 23.5M) and of the 3 runs beside it, and both guards of trysm-productivity-2 are read over the units closed in the same period; `baseline.md` or a `result.md` of the work says "improvement" for a skill only as trysm-productivity-11 says, and "no improvement" otherwise, with the numbers. | Open |

## Left from the reviews of U2

Reviews stored in `edd/review-results/trysm-productivity/`: `19436891c2da-2.json` and `-3.json` (their WARNING were fixed by `fc611a79`, one fix round of the two allowed) and `fc611a7933dd-2.json` (0 CRITICAL).

- Not reproduced: `fc611a7933dd-2` F1 and F2 (WARNING, a cut output of the batch read leaves lines missing from the middle). The verifier ran the command over 163,689 bytes: the Bash tool saves the full output to a file, names it and shows only the first 2 KB, so nothing is dropped from the middle and "read with the Read tool what it did not print" covers it (`fc611a7933dd-2.verifier.json`).
- Carried, SUGGESTION, not opened as units: `fc611a7933dd-2` F3 (reproduced, on base too: a listed file named like `a=b.md` is read by `awk` as an assignment and skipped with no error; a `./` before each path would avoid it) and F4 ("one Grep tool call" may push an explorer into one over-broad search); `19436891c2da-3` F3, F5, F6, F7 and `-2` F3 (quoting of the paths, "read the whole part first" against steps that find more files, and the test pinning exact words).

## Left from the reviews of U3

Reviews stored in `edd/review-results/trysm-productivity/`: `e0ea9543fbc0-2.json` and `-3.json` (7 WARNING and 1 SUGGESTION that were fixed by `8a5cb7f4`, one fix round of the two allowed) and `8a5cb7f4417e-2.json` (0 CRITICAL). The record of the unit is [u3-ci-watch.md](u3-ci-watch.md).

- Carried, WARNING, not fixed: `8a5cb7f4417e-2` F1 (the two retries of step 1, for `no checks reported` and for an empty `gh run list`, have no delay: "run it once more" runs at once and "after the next call of another task" is undefined when nothing else is pending, so an agent can stop with "no check has started" when a run would have appeared a moment later). A wait would need a foreground sleep, which Claude Code blocks; the cost is at most one extra call, and U4 shows how often it happens (trysm-productivity-18).
- Carried, SUGGESTION, not opened as units: `8a5cb7f4417e-2` F2 (the `exit=1` definition does not name the `no checks reported` case, which another sentence covers) and F3 (the record says the four changes were not run again because they change words, but the pick of the run named `CI` and the stop rules change what the agent does); `e0ea9543fbc0-2` F4 (with some awks a missing file aborts the batch read), F5 (the condition "still running" is vague, and "Run the check again" of step 2 does not say whether it repeats the long wait); `e0ea9543fbc0-3` F6 (the test of denied commands reads only the first word of each code span).

## Done when

`baseline.md` exists, each candidate family is built or closed with its numbers, and the last unit has measured the result against the baseline: an improvement is claimed only as the rule above says.

Delivery: a `feat/*` branch, a pull request, a merge commit to `main` with CI green (`technology.md` `Delivery default`).

Next step (2026-12-21): U1 and U3 are done and U2 is closed with its check not met (trysm-productivity-17); PR #859 is merged and 7.2.0, which holds U2 and U3, is released and installed in `~/.claude`, the instance the owner works in since then (audit-2026-12-21-7); `~/.claude-instances/playbook` still has 7.1.0. U4 starts when 3 runs of `audit` and 3 of `close` have started after the install, and measures the text of U2 and U3 on them; the first `audit` is the one of audit-2026-12-21-7. The tool runs from `telemetry/`: build it with `go build -o /tmp/telemetry ./cmd/telemetry` and run `skills` as `baseline.md` says; the numbers of the second half of this spec came from reading the raw logs (the `Skill` call that opens a run, the tool of each call), which `telemetry` does not print. A run made in an instance with an older plugin does not count.
