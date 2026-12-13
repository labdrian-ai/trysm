# telemetry

Measure what the agent workflow costs and how healthy the flow is, for the owner, from what the system already records (telemetry-1, -2, -3). It is the Phase 10 of the roadmap written before the playbook, which the cleanup left for last (audit-2026-12-10-5). Type: feature on the project's technology.

Delivery: a `feat/*` branch, a pull request, a merge commit to `main` with CI green (audit-2026-11-25-3), one per unit that changes code.

No new technology and no new skill: Go, standard library only, in the module `telemetry/` that exists, with its guarantees (`docs/architecture/adr-telemetry-cost-baseline.md`): logs opened read-only, no network, byte-identical output for unchanged input.

## What it answers

Four questions (telemetry-4), each with the data that exists today:

| Question | Data it reads |
|---|---|
| Cost by role and by unit | Claude Code session logs and the `.meta.json` of subagents (what `telemetry/` reads). |
| Yield of the reviews | `edd/review-results/**`: findings by severity and by row, and what the verifier reproduced. |
| Fix rounds by unit | The commits and `edd/review-results/**`: rounds that follow a reviewed commit, and how many reach the cap of two. |
| How workflows and role chains end | The workflow log (`closed` completed or abandoned, `paused`, `resumed`, observations unavailable) and the role-chain records (`interrupted` and its `resume_reason`), both under the state home of trysm. |

Known gaps, which the baseline measures and does not hide: no hook logs its decisions; the workflow log has no failure or retry kind, so a failure cannot be told from a pause; review results and role-chain records carry no timestamp, so time and unit come from git; nothing links a session to a unit, so cost by unit needs a join that may not exist.

## Out of scope

- Shipping it: no verb of `trysm`, nothing in the plugin, nothing sent anywhere (telemetry-2).
- New recording of any kind (telemetry-3); a later unit may propose it from the baseline, and the owner decides it then.
- Hook latency (`tools/session-baseline`, trysm-efficiency-3).
- The other measures of Phase 10 that nothing records today: candidates, drafts and promotions of procedural memory (pull request #815), abstention and memory availability.

## Limits (Proposed, accepted with the spec)

- The report prints counts, ratios and category keys; never the text of a finding, a command, an output, a file path or any conversation.
- A question the data cannot answer prints the gap, not an estimate.

## Units

The first unit is a baseline: later units build only what its numbers justify (the rule of this repository's `CLAUDE.md`).

| Unit | What | Check |
|---|---|---|
| U1 | Baseline: measure the four questions on this machine's data with throwaway scripts, and write `baseline.md` in this folder. No code is committed. | `baseline.md` holds, for each question, a number and the command that gave it, or the gap and what would close it; the wiki check passes. |
| U2 | A reader in `telemetry/` for `edd/review-results/` (findings by severity, evidence class and cause, and the verifier's verdicts, by feature and by month from git) and for the `Review-Fix:` trailer (fix commits by round and by feature, from 2026-12-05) (telemetry-6). | On this repository at commit `3bbbf874`, the report counts 1,415 results, 2,180 findings (3 BLOCKER, 8 CRITICAL, 766 WARNING, 1,403 SUGGESTION), 367 verdicts (267 reproduced, 33 not-reproduced, 67 not-run) and 21 fix commits (17 first round, 4 second); a test proves the output holds no finding text and no path; the module's tests pass. |
| U3 | The branch of each call joins the cost report: context tokens by branch, and by work and unit when the branch name holds a work folder of `docs/playbook/works/` and `uN` (telemetry-6). | A fixture test proves the join, a branch with no work and a branch with no unit; on the playbook instance's logs up to 2026-12-13, the share on a branch that names a work is within 1 point of 73.5%, and 9 units have a figure (the logs are live files, so the share is compared, not equal). |
| Q4 | Dropped: the owner decided the workflow log is no longer part of the flow (telemetry-7). | The gap stays in `baseline.md`. |

## Progress

- U1 done on 2026-12-13: [baseline.md](baseline.md). Q1 and Q2 have numbers and commands; Q3 only from 2026-12-05 (the first `Review-Fix:` trailer); Q4 has no data after 2026-11-25, when the workflow log and the role-chain records stopped being written. U2, U3 and the wait on Q4 were accepted by the owner (telemetry-6).
- U2 done on 2026-12-13: `telemetry reviews [--repo DIR] [--json] [--top N]` (`telemetry/reviews.go`, `telemetry/history.go`, `telemetry/cmd/telemetry/reviews.go`). On this repository, whose `edd/` tree is the one of `3bbbf874`, it prints 1,415 results, 2,180 findings (3 BLOCKER, 8 CRITICAL, 766 WARNING, 1,403 SUGGESTION), 367 verdicts (267 reproduced, 33 not-reproduced, 67 not-run) and 21 fix commits (17 first round, 4 second, none over the cap), by feature and by month. By feature, a fix commit counts once in each feature it names: `trysm-launch` 13, `trysm-cleanup` 6, `edd-rename` 1, `skills-odd-wording` 1 (the 18 references of the baseline count a commit once per head it names). `TestReviewReportHoldsNoText` and `TestReviewsPrivacy` prove the output holds no finding text, location, command or path; `go test -count=1 ./...` passes with 96.3% and 94.3% coverage. Staticcheck panics under the local Go 1.27.3, on `main` too; with `GOTOOLCHAIN=go1.26.1` it passes on the module and the tests pass again.

- U3 done on 2026-12-13: `telemetry report --works DIR [--project TEXT]` adds the groups by branch, by work and by unit and the share on a branch that names a work (`telemetry/attribution.go`; a branch names a work when what follows its first slash is a folder name or starts with it and a dash, and a unit when only `-uN` follows). A fixture test (`TestJoinBranchesToWorksAndUnits`) proves the join, a branch with no work (`main`, no branch) and a branch with no unit (`docs/demo-define`). On the playbook instance's logs, `--project labdrian-sdd-overlay --works docs/playbook/works`, it prints 73.7% on a branch that names a work (baseline 73.5%, 0.2 points apart) and 14.0% on a unit, over 8,404 calls. It gives 10 units, not 9: the 9 of the baseline plus `telemetry-u2`, the branch of U2, which did not exist when the baseline was measured. A flag was added that the unit did not name, `--project`, because the share is that of one repository and the instance holds 18 projects (a technical choice inside the accepted spec).
- Q4 dropped on 2026-12-13 (telemetry-7). Left: the push and the pull request of the local branches `docs/telemetry-define`, `feat/telemetry-u2` and `feat/telemetry-u3`, which are the owner's. Then `close`.

## Left open

- Dollars: the cost is in context tokens, because Claude logs record none and the module ships no prices; they need the owner's `--prices` file.
- Fix rounds before 2026-12-05, which carry no `Review-Fix:` trailer; closing it is a rule to write (the trailer on every fix commit), not a recording to add.
- The unit a review result belongs to: a result names its feature, not its unit.
- Cost by unit only from 2026-11-18 on, the first day of the branches `feat/<work>-uN` in the playbook instance's logs.
- Recording that nothing has today (decisions of the hooks, a failure kind in the workflow log) is not built, and question 4 is dropped (telemetry-3, -7).
- Delivery: `docs/telemetry-define`, `feat/telemetry-u2` and `feat/telemetry-u3` are local and stacked; the push and the pull request are the owner's.

## Done when

The four questions are answered by the report of `telemetry/` run on this repository's data, or by a gap that the baseline names and the owner accepted; the module's tests and the wiki check pass, and `telemetry/README.md` says what it reads.
