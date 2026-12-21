# U3: `close` waits for CI in one call

Run on 2026-12-21, in the checkout of `feat/trysm-productivity`. The change is in `skills/close/references/steps.md` and its copy `plugins/trysm/skills/close/references/steps.md`, pinned by `engine/plugingen/skills_close_ci_test.go`: a paragraph under the title (read the files of a step with one command, send independent calls in one message), the wait for CI at the end of step 1, and "run `check-wiki.sh` once" at the end of step 5. The cut is in the number of calls, not in what they print (trysm-productivity-12). In the 14 runs of `close` of 2026-12-09 to 2026-12-21, 31 of the 68 `gh` calls came right after another `gh` call, mostly loops on `gh pr checks` and `gh run list`, and the steps said nothing about waiting.

The check of the unit asks for the command the steps name, run on checks that are still running, with its output. What ran is two things and not one: the live run of `gh pr checks 859 --watch --interval 10` with no redirect to `/dev/null`, on checks that were still running (section a), which shows the final state of every check in one call; and the exact command of step 1, with `--interval 30` and the redirect, only on checks that had ended (section b). So the exact text of step 1 on running checks was not run here; it is to be run live on the first push of this branch, when the checks of the pull request #859 run again. The last section says what else was not run.

After the review of `e0ea9543` (fix round 1) the text of step 1 changed in four places, and the sections below were not run again for them since they change words and not commands: the run named `CI` is the one to wait for after a push to `main`, with the case of an empty list; the retry for `no checks reported` stops after one more run; `exit=1` says what it means; and the claim about `run_in_background` is cut to what the description of the tool says.

## (a) A live run of the watch, 2026-12-21 19:36 to 19:38 UTC

The main session ran `gh pr checks 859 --watch --interval 10` while the checks of the pull request #859 were running, with its output saved to a file and the start and end times and the exit code written around it. The file has 191 lines. It starts at 2026-12-21T19:36:25Z and ends with `exit=0 seconds=106` at 2026-12-21T19:38:11Z: the command returned by itself, exit 0, 106 seconds after it started, and all 14 checks `pass`. The first table showed `pending` for `Engine Tests` and `Deterministic Check Runner` (11 `pending` lines over the refreshes). The final table, the 14 lines before `exit=0 seconds=106`:

```text
Actuals Record Validator	pass	26s	https://github.com/labdrian-ai/trysm/actions/runs/50881868275/job/157055272616
Archguard Tests	pass	40s	https://github.com/labdrian-ai/trysm/actions/runs/50881868275/job/157055272349
Archive Reconcile Guard	pass	20s	https://github.com/labdrian-ai/trysm/actions/runs/50881868275/job/157055271776
Deterministic Check Runner	pass	1m40s	https://github.com/labdrian-ai/trysm/actions/runs/50881868275/job/157055272709
Engine Tests	pass	3m31s	https://github.com/labdrian-ai/trysm/actions/runs/50881868275/job/157055272477
Entry Contract Validator	pass	16s	https://github.com/labdrian-ai/trysm/actions/runs/50881868275/job/157055272588
Identity Tests	pass	49s	https://github.com/labdrian-ai/trysm/actions/runs/50881868275/job/157055272452
Merge Lands A Reviewed Tree	pass	17s	https://github.com/labdrian-ai/trysm/actions/runs/50881868275/job/157055272619
Plugin Package	pass	24s	https://github.com/labdrian-ai/trysm/actions/runs/50881868275/job/157055272473
Session Baseline Tool	pass	22s	https://github.com/labdrian-ai/trysm/actions/runs/50881868275/job/157055272667
Shell Lint	pass	10s	https://github.com/labdrian-ai/trysm/actions/runs/50881868275/job/157055272598
TUI Tests	pass	55s	https://github.com/labdrian-ai/trysm/actions/runs/50881868275/job/157055272720
Telemetry Cost Baseline	pass	38s	https://github.com/labdrian-ai/trysm/actions/runs/50881868275/job/157055272483
Test Changed Tool	pass	21s	https://github.com/labdrian-ai/trysm/actions/runs/50881868275/job/157055272542
```

Finding: without a redirect the output repeats the table at every refresh. In the 191 lines the table of 14 lines is printed 12 times (168 lines): 10 times under the header `Refreshing checks status every 10 seconds. Press Ctrl+C to quit.` and 2 more without it at the end. Each table carries the whole state, so a call that read this output would carry about 190 lines of which 14 matter. That is why the command of the steps sends the watch to `/dev/null` and prints the table once, after it.

## (b) The command of step 1, on the pull request 859

The command of step 1 with `<n>` = 859, run at 2026-12-21T19:41:27Z. The checks of the pull request had ended, so it returned at once (2 seconds, `date` before and after). The output of that first run was not saved; the output below is from a repeat of the command a few minutes later, when the checks had ended too:

```text
exit=0
Actuals Record Validator	pass	26s	https://github.com/labdrian-ai/trysm/actions/runs/50881868275/job/157055272616
Archguard Tests	pass	40s	https://github.com/labdrian-ai/trysm/actions/runs/50881868275/job/157055272349
Archive Reconcile Guard	pass	20s	https://github.com/labdrian-ai/trysm/actions/runs/50881868275/job/157055271776
Deterministic Check Runner	pass	1m40s	https://github.com/labdrian-ai/trysm/actions/runs/50881868275/job/157055272709
Engine Tests	pass	3m31s	https://github.com/labdrian-ai/trysm/actions/runs/50881868275/job/157055272477
Entry Contract Validator	pass	16s	https://github.com/labdrian-ai/trysm/actions/runs/50881868275/job/157055272588
Identity Tests	pass	49s	https://github.com/labdrian-ai/trysm/actions/runs/50881868275/job/157055272452
Merge Lands A Reviewed Tree	pass	17s	https://github.com/labdrian-ai/trysm/actions/runs/50881868275/job/157055272619
Plugin Package	pass	24s	https://github.com/labdrian-ai/trysm/actions/runs/50881868275/job/157055272473
Session Baseline Tool	pass	22s	https://github.com/labdrian-ai/trysm/actions/runs/50881868275/job/157055272667
Shell Lint	pass	10s	https://github.com/labdrian-ai/trysm/actions/runs/50881868275/job/157055272598
TUI Tests	pass	55s	https://github.com/labdrian-ai/trysm/actions/runs/50881868275/job/157055272720
Telemetry Cost Baseline	pass	38s	https://github.com/labdrian-ai/trysm/actions/runs/50881868275/job/157055272483
Test Changed Tool	pass	21s	https://github.com/labdrian-ai/trysm/actions/runs/50881868275/job/157055272542
```

It printed `exit=0` and the 14 lines of the final state, in one call. The same command was run once more with the Bash tool's `run_in_background` set, at 19:43:30Z: the tool answered with the name of an output file at once, the session was told when it ended (about 2 seconds later), and the output file held the same `exit=0` and the same 14 lines.

## (c) The form for a run of `main`

On the commit `c26a5ca1f91eb516145af07c29b1c0d49e44a599` of `main`, finished. `gh run list --commit <sha> --json databaseId,name,status` prints one run for each workflow that ran on that commit, here three, so the run to wait for is the one named `CI`:

```text
[{"databaseId":50849619989,"name":"Acceptance","status":"completed"},{"databaseId":50849438908,"name":"Release Tagging","status":"completed"},{"databaseId":50849437968,"name":"CI","status":"completed"}]
```

`gh run watch 50849437968 --exit-status --interval 30 > /dev/null 2>&1; echo "exit=$?"` printed `exit=0`. Without the redirect the same call prints one line, `Run CI (50849437968) has already completed with 'success'`, because the run had ended.

Plain `gh run view 50849437968` prints too long: 105 lines and 7,136 bytes, of which the jobs are 14 lines and 83 lines are the section `ANNOTATIONS`, 27 annotations of two kinds (14 times "Node.js 20 is deprecated", 13 times "Restore cache failed"), the same text for each job. The text of the steps therefore does not name the plain `gh run view <id>`; it names `gh run view <id> --json conclusion,jobs --jq '.conclusion, (.jobs[] | .conclusion + " " + .name)'`, which prints the conclusion of the run and the conclusion and name of each job, 15 lines and 393 bytes:

```text
success
success Shell Lint
success Test Changed Tool
success Merge Lands A Reviewed Tree
success Engine Tests
success Archive Reconcile Guard
success Archguard Tests
success TUI Tests
success Entry Contract Validator
success Deterministic Check Runner
success Telemetry Cost Baseline
success Plugin Package
success Actuals Record Validator
success Session Baseline Tool
success Identity Tests
```

The same form on a finished run that failed, the run 50838116820 (`CI` of the pull request of `feat/trysm-standalone-close`): `gh run watch 50838116820 --exit-status --interval 30 > /dev/null 2>&1; echo "exit=$?"` printed `exit=1`, and the shortened `gh run view` printed `failure` for the run, `failure Engine Tests` for the job that failed and `success` and the name for the other 13. The plain form printed 122 lines for it; its one useful annotation, `X Process completed with exit code 1.`, says nothing that the line `failure Engine Tests` does not.

## The paragraph: the batch read

The command of the paragraph, `awk '{ printf "%s:%d: %s\n", FILENAME, FNR, $0 }' f1 f2 ...`, run over `skills/close/SKILL.md` and `skills/close/references/steps.md`, printed the 50 lines of both, each one prefixed with its file and its line number (`skills/close/SKILL.md:1: ---`), in one call.

## Not verified

- The `gh run watch` form was run only on finished runs, one that passed and one that failed, not on a run that was still going.
- The exact command of step 1 was not run on checks that were still running: with `--interval 30` and the redirect it ran only on checks that had ended (the section b), and the live run of the section a used `--interval 10` and no redirect. It is to be run live on the first push of this branch, when the checks of the pull request #859 run again.
- The message `no checks reported` is not reproduced here. It is recalled from the log of the session 4b4b36f3 of 2026-12-10, where an agent handled it in a loop, and the text of the steps ("the run has not started yet") is written from that. The retry that stops after one more run when `gh` prints `no checks reported` again was not run either.
- An empty list of `gh run list --commit <sha>` because no run has started was not reproduced, nor the rule for it (run it once more after the next call of another task, then say that no run has started). The pick of the run named `CI` was run on one commit, the one of the section c, whose list held three runs.
- `exit=1` was run only for `gh run watch --exit-status` on a finished failed run. That of `gh pr checks <n> --watch` on a failed check was not run, nor the case where `gh` could not read the checks; the text says that `exit=1` is either, and that the table or the error printed after it says which.
- The Bash tool's limit of 10 minutes (`timeout` at 600000) and the sentence that `run_in_background` keeps the command running until it ends are what the descriptions of the tool say; no call here ran so long. A watch that the limit cut, run again in the background on checks that are still going, was not run: the background call of the section b ran for 2 seconds.
- `gh` is installed in this session; the sentence for a session without `gh` was not run.
