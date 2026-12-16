# trysm-efficiency

Learned: 2026-12-02

## What and why

The owner wants trysm, the next name of this overlay, to cost less time and fewer tokens per change. T4 of the earlier work took more than 9 hours of fix rounds and the owner judged the chain slower than gentle-ai (memorycard #6216). The convergence work (playbook-v5-convergence) already removed most of that chain, and the efficiency ideas taken from github.com/morluto/rea and github.com/andresfrei/playbook were deferred to this work (playbook-v5-convergence-12).

No number says today where the time and tokens go. So the work measures first and cuts after (trysm-efficiency-1): a repeatable baseline of three things (trysm-efficiency-2), then only the cuts the baseline justifies.

## Out of scope

- Changing the build mode, the review gates or the roles (playbook-v5-convergence-3, -8).
- Money cost: the measures are tokens and time.
- Shipping the measuring tool to users: it is not deployed by `labdrian apply` (trysm-efficiency-3).
- Any cut outside the four families of trysm-efficiency-4.

## Technology and skills

The measuring tool is a new Go module under `tools/`, read-only, standard library only; it adds no dependency (R9). No skill needs to be installed or written.

## Units

Each unit fits one short session and ends with its check passing.

| # | Unit | Check | State |
|---|---|---|---|
| U1 | Module `tools/session-baseline`: reads Claude Code transcripts (`.jsonl`) and prints, per session and per subagent, tokens (input, output, cache read, cache creation) and wall time, as a table and as JSON. | Tests over fixture transcripts; on one real session the printed totals equal the sum of the `usage` of its assistant messages, each message counted once (Claude Code writes one line per content block and repeats the `usage` on each, so summing lines counts it several times). | Done |
| U2 | The same module measures each hook and verb of `labdrian` (median and slowest of N runs, and bytes printed to the agent), and the bytes loaded at session start (rules, wiki README, memory listing). | Tests with fake commands; the output lists every hook of the installed `settings.json`. The tool lists every hook, and runs only those that `-run` selects, because a hook can write (`memorycard session ingest`) or notify (`moshi-hook`); the verbs to measure are named with `-command`. | Done |
| U3 | Run U1 and U2 on this machine, write `docs/playbook/works/trysm-efficiency/baseline.md` (dated numbers and the command that repeats them), and propose which candidate cuts become units. The owner chooses; the choice is a decision. | The report exists; each number is reproduced by the command written in it; the owner's choice is recorded in `decisions.md`. | Done: `baseline.md`, choice in trysm-efficiency-6. |
| U4 | Output budget and recovery hints: `labdrian status` prints a summary first and has a byte limit (470 KB today); `labdrian version` stops waiting 2 s on `git fetch`; each error of these verbs names its recovery action. Details are defined with the owner when the unit starts (R6). | `session-baseline hooks -command` shows `status` and `version` before and after; the docs test and README section of each changed verb in the same commit. | Done: details in trysm-efficiency-7. `status` 469,504 to 6,465 bytes (median 802 to 889 ms); `version` 2,001 to 48 ms. No docs test pins these two verbs; the README sections changed. |
| U5 | The 4 tests that fail on a clean branch are fixed or recorded as known: `engine/cmd` `TestCIJobRunsReviewAnchorOnPullRequestsAndMain`, `longterm-mem/cmd/longterm-mem` `TestGoldenPinsTheJSONErrorsOfTheToolchain` and `TestPromoteAddressMapGolden`, `tools/entry-contract-validator` `TestBundleAssetsAreTrackedAndVersionMatched`. | `go test -count=1 ./...` passes in the four modules, or each remaining failure has a recorded reason. | Done: the 4 failures of the spec plus 8 that U1 and U4 had added were fixed, except two recorded as known. Fixed: the `ci.yml` job `test-session-baseline` (U1) moved after `test-telemetry`, out of the slot the review-anchor test pins; the 7 routing pins of `engine/installer` (U4 changed the `status` output; `testdata/routing_pins.golden` edited by hand); `entry-contract-validator` no longer expects the deleted skill `inception-pipeline`. Known: `TestGoldenPinsTheJSONErrorsOfTheToolchain` and `TestPromoteAddressMapGolden` of `longterm-mem/cmd/longterm-mem` fail only on Go 1.27.3 (encoding/json names `jsontext.Value`); `longterm-mem/go.mod` says 1.26.1, which CI uses, and the test says its goldens change with a Go upgrade. |
| U6 | Tests selected by change: the local check runs the modules and packages the diff touches, and the whole suite once per batch. | Time of the local check before (about 290 s) and after on a one-package diff; the whole suite still runs once per batch. | Done: `tools/test-changed` (trysm-efficiency-8). Whole suite (`-all`) 216.5 s, sequential, two known failures in `longterm-mem`; a one-file diff in `tools/session-baseline` 2.2 s; a diff in `engine/gitfs` 84 s, because `engine/cmd` (82 s) imports it, plus two modules that depend on `engine`. A change to `.github`, `skills` or any folder outside every module runs the whole suite (`docs/playbook/` runs `engine` only; a test pins that zone). The review at close found that tests that build a package they do not import were skipped; `Builds` now lists them and a test pins the list. |
| U7 | Explore agent on haiku, installed by `labdrian apply`, and the model chosen when the session opens. The baseline does not justify it (Explore is 0.3% of cache-read tokens); the owner chose it (trysm-efficiency-6). | `session-baseline sessions` shows Explore runs on haiku; before and after tokens of Explore. | Built: `agents/Explore.md` and its manifest row (trysm-efficiency-9). Before: 0.96 M cache-read tokens in 2 runs (`baseline.md`). After (2026-12-01, `~/.claude/agents/Explore.md` copied by hand, `apply` not run): 1 run on `claude-haiku-5-5`, 0.11 M cache-read tokens, 4.1 k output, 20 s; before, 0.96 M in 2 runs, 0.48 M each. One run, medium breadth: a hint, not a measure. Done at the close of 2026-12-16: the deployed `~/.claude/agents/Explore.md` is identical to `agents/Explore.md`. |
| U8 | Guards with a baseline that only shrinks, and an unknowns ledger. First check the sources for what they are; if nothing is found, report it and close the unit without building. | A written finding from the sources, then a build with before and after numbers, or the unit closed with the reason. | Closed without building (trysm-efficiency-10): finding in `u8-sources.md`. |

U9 and U10 were added on 2026-12-16 from a second measurement, outside the four families by the owner's choice (trysm-efficiency-11):

| # | Unit | Check | State |
|---|---|---|---|
| U9 | CI starts on pull requests and on pushes to `main` alone. | `gh run list --workflow ci.yml --event push` lists no run on a branch other than `main` for a commit pushed after the merge. Before: 52 of the 142 runs from 2026-12-09 to 2026-12-16. | Done: `ci.yml` and `engine/cmd/ci_triggers_test.go`, merged by pull request #853 (`7847d9b7`); the branch of the pull request had one run, of event `pull_request`, and the merge started CI on `main`. |
| U10 | The tests of `engine/cmd` take less time, with the same tests passing (trysm-efficiency-12). | Median wall seconds of three runs of `go test -count=1 ./cmd/` in `engine`, on this machine and in one session, at the base and at the head of the unit; no test is removed or skipped. | Done: median 94.6 s to 52.9 s on 2026-12-16 (112.2, 94.6 and 91.8 at `022c41a6`; 51.6, 52.9 and 58.4 at `250a9674`); the 2,676 tests and subtests of the base pass, and one guard test was added. Four changes: `TestMain` keeps Go's build cache, which its temporary `HOME` was emptying for every test that builds the program; the binding-lock test waits 50 ms instead of 2 s twice; the four tests that wait out the registry lock's 2 s and the cases of seven golden tests run in parallel; the workflow verbs take their probe deadline from `deps.probeTimeout` (5 s in the program, 100 ms in the test of a hung stat). The rule to use `test-changed` while building was not built (trysm-efficiency-12). |

The review of U9 (`edd/review-results/trysm-efficiency/e3c52b2dda58-2.json`) has no CRITICAL. Its warnings are not fixed: F1 (a job might depend on a branch push) is not reachable, the only condition on the event or the ref in `ci.yml` being that of `review-anchor`; F3 (the package of the test file might not be `main`) is false; F2 (the test fails on an equivalent rewrite of the triggers) is accepted, since it pins the block as `TestCIJobRunsReviewAnchorOnPullRequestsAndMain` pins its job. Suggestions F4 and F5 are carried.

The review of U10 (`edd/review-results/trysm-efficiency/250a9674e3d6-2.json`, over its one commit with a `Risk:` item) has no CRITICAL. Its warnings are not fixed: F1 (`Lifecycle.WithProbeTimeout` takes a duration that is not positive) is not reachable, its only caller passing `deps.probeBound()`, which is always positive; F2 (the diff does not show how the field is read or initialised) is answered by the code, `NewLifecycle` setting the 5 s default and `probe` reading the field. Suggestions F3 and F4 are carried.

Candidate cuts, from which U3 proposes (trysm-efficiency-4):

- Output budget and recovery hints: summary first, paging and a byte limit in the output of verbs and hooks of `labdrian`; each error names its recovery action (rea).
- Tests selected by change: the local check runs the modules and packages the diff touches, and the whole suite once per batch.
- The Explore agent on haiku, installed by `labdrian apply`, and the model chosen when the session opens, not in the middle (andresfrei/playbook, `sessions.md`).
- Architecture guards with a baseline that only shrinks, and a ledger of unknowns with a revision. Not found in the sources read for rea; to be checked in U3 before it becomes a unit.

## Done when

The baseline of U3 can be repeated with one command, and every cut built after it shows its before and after numbers in the tool.

Delivery: a `feat/*` branch, a pull request, a merge commit to `main` with CI green (technology.md `Delivery default`).

## Left open

Closed on 2026-12-16. The reviewer of the close read U9 and U10, with the three test-only commits that no stored review had read, and found nothing. Not done, none of them blocking:

- `engine/cmd/ci_triggers_test.go` pins the triggers as text and does not check the `if` of the job `review-anchor`; it reads `ci.yml` by a path relative to `engine/cmd` (suggestions F4 and F5 of the review of U9).
- In `engine/cmd/workflow_presence_test.go`, the elapsed bound of the hung-stat test is derived from the 5 s default and not from its 100 ms deadline, and the test is still skipped under `-short` though it is now fast (suggestions F3 and F4 of the review of U10).
- The parallel golden subtests of `engine/cmd` share the `XDG_STATE_HOME` and `STATE_DIR` of `TestMain`; no verb they run today touches them, so a new case that runs a verb that writes state has to set its own (reviewer of the close).
