# trysm-productivity

Status: Accepted on 2026-12-21 (trysm-productivity-5).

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
| U1 | Baseline. `telemetry` assigns each call to a unit by the windows between the unit commits of each work since 2026-12-09, and reports for each unit the three measures. `baseline.md` adds the evidence of the three families: for the subagents, calls and context by type and by unit, plus the categories of a hand-read sample of 20 `general-purpose` runs (counts only, no text); for the reviews, the launches and the findings by severity for each commit with a risk item, and the findings only the blind launch reported; for `audit` and `close`, the context read by each run of the skill, its explorers included. | A test shows that the context of the units plus the unassigned calls equals the total of the report and that no call is assigned twice; the same report run twice over the same logs prints the same numbers; three units picked by hand match their session transcripts; `baseline.md` holds the three measures for each unit of the works since 2026-12-09 and the evidence of each family; `go test` of `telemetry/` passes. | Open |
| U2 | Defined after U1. | | Open |

## Done when

`baseline.md` exists, each candidate family is built or closed with its numbers, and the last unit has measured the result against the baseline: an improvement is claimed only as the rule above says.

Delivery: a `feat/*` branch, a pull request, a merge commit to `main` with CI green (`technology.md` `Delivery default`).

Next step (2026-12-21): build U1 in a clean session, `Build mode: main`, on the branch `feat/trysm-productivity` (committed, not pushed). Read first `telemetry/README.md`, `telemetry/cmd/telemetry/README.md` and `telemetry/attribution.go`, which joins a branch to a work and a unit today. The report runs from `telemetry/` as `go run ./cmd/telemetry report --claude-root /home/labdrian/.claude-instances/playbook/projects --project labdrian-sdd-overlay --works ../docs/playbook/works` (the root is the `projects` folder, not the instance) and printed 10,707 calls of 25,390 on 2026-12-21, 9.49k of them with no unit; `telemetry reviews --repo <root>` reads the stored reviews. The new code is checked with the gofmt of Go 1.21 and staticcheck as `.claude/rules/go-format.md` says. U1 ends with `baseline.md` in this folder and the row of U1 marked Done with what was counted.
