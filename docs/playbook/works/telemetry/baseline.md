# Baseline of telemetry (U1)

Measured on 2026-12-13, on this machine's data, with the module `telemetry/` as it is and throwaway scripts that are not committed (telemetry-5). Every figure is a count, a ratio or a category key; no finding text, command, output or path is printed (the limit of the spec).

"This repository" below means the Claude Code project folders whose name holds `labdrian-sdd-overlay`, without the `-tmp-` scratch ones. Cost is in context tokens (input + cache read + cache write) because Claude logs record no dollars and the module ships no prices (`cost_usd` is `n/a` in every row, `cost_calls` 0).

## Q1. Cost by role and by unit

| Scope | Calls | Context tokens | Main thread | Subagents |
|---|---|---|---|---|
| `~/.claude/projects`, all 58 projects, 2026-07-30 to 2026-12-13 | 161,461 | 35.92 B | 45.2% | 54.8% |
| `~/.claude-instances/playbook/projects`, all 18 projects, 2026-11-18 to 2026-12-13 | 21,651 | 2.99 B | 82.1% | 17.9% |
| this repository, playbook instance only | 8,338 | 1.35 B | 78.6% | 21.4% |

By role (`agentType` of the subagent `.meta.json`), share of context tokens:

- All projects, `~/.claude`: `general-purpose` 28.2%, `builder` 8.2%, `sdd-apply` 6.2%, `workflow-subagent` 6.2%, `shaper` 1.4%, `verifier` 1.1%, `reviewer` 0.5%, `trysm:reviewer` 0.1%.
- This repository, playbook instance: `general-purpose` 14.1%, `playbook:reviewer` 4.3%, `playbook:auditor` 1.6%, `fork` 0.7%, `Explore` 0.5%. `playbook:builder` is absent in this repository.
- Cache read is 97.4% and 97.1% of the context of the two roots; the context read per output token is 248.9 and 144.9.

Commands:

```bash
cd telemetry && go build -o "$SCRATCH/telemetry" ./cmd/telemetry
"$SCRATCH/telemetry" report --claude-root ~/.claude/projects --json | jq '.summary, .by_role, .by_agent_type'
"$SCRATCH/telemetry" report --claude-root ~/.claude-instances/playbook/projects --json | jq '.summary, .by_role, .by_agent_type'
```

The "this repository" row and the per-role shares for it are not in the report (it has no project by agent-type table): a throwaway script read the same files, kept one call per `message.id`, and summed context tokens by the `agentType` of the file's `.meta.json`. It agrees with the report's project rows to 0.3% (8,338 against 8,318 calls). The `~/.claude` root has one unreadable file (`unreadable_files=1`, an I/O error) that both the report and the script skip.

By unit: the join exists, through the branch. Every assistant line of this repository's logs carries `gitBranch` (234,117 of 234,117, duplicates included), and the branches of the current flow are named `feat/<work>-uN`. Share of context tokens on a branch whose name holds a work that still has a folder in `docs/playbook/works/`:

| Root | Names a work | Names a unit (`uN`) | Units with a figure |
|---|---|---|---|
| `~/.claude`, this repository | 4.0% | 0.0% | 0 |
| playbook instance, this repository | 73.5% | 13.7% | 9 |

The rest is `main`, `fix/*`, `wip/*`, `chore/*`, `docs/*` and the branches of works that have no folder in `docs/playbook/works/`. So cost by unit is measurable for the units built from 2026-11-18 on, and for no earlier one. A session that defines or closes a work runs on `main` or `docs/*` and has no unit.

Gaps: dollars (needs the owner's `--prices` file; the module will not guess); the cost of one unit that spans several branches or sessions; the sessions of other machines.

## Q2. Yield of the reviews

Source: `edd/review-results/` holds 3,277 JSON files in 24 features: 1,415 results (`<head12>-<n>.json`), 213 verifier replies, 882 sweeps, 127 exemptions, 236 `sweeper` records (candidates, no findings), 403 `polisher` records and 1 verdict file of a polisher. The `polisher` records hold findings in another shape (an array of tuples, not the `reply.findings` objects); they are not counted below.

| | All 24 features | 11 features, results dated 2026-11-18 or later |
|---|---|---|
| Results | 1,415 | 714 |
| With at least one finding | 976 | 542 |
| BLOCKER / CRITICAL / WARNING / SUGGESTION | 3 / 8 / 766 / 1,403 | 0 / 7 / 505 / 870 |
| Evidence `deterministic` / `inferential` | 539 / 1,641 | 355 / 1,027 |
| Cause `introduced` / `worsened` / `behavior-activated` / `pre-existing` / `unknown` | 1,800 / 53 / 65 / 42 / 220 | 1,137 / 22 / 43 / 24 / 156 |
| Verifier replies | 213 | 69 |
| Verdicts `reproduced` / `not-reproduced` / `not-run` | 267 / 33 / 67 | 129 / 15 / 65 |

Commands (the whole-tree columns):

```bash
find edd/review-results -regextype posix-extended -regex '.*/[0-9a-f]{12}-[0-9]+\.json' -print0 \
  | xargs -0 jq -r '.reply.findings[].severity' | sort | uniq -c
find edd/review-results -name '*.verifier.json' -print0 | xargs -0 jq -r '.verdicts[].result' | sort | uniq -c
```

The date of a result is its first commit on `edd/review-results` or the legacy `odd/review-results` (`git log --no-renames --diff-filter=A --name-only`), since the files carry no timestamp. The `evidence_class` and `causal_disposition` columns use the same `jq` with that field.

Reading: about 1 finding in 3 is a WARNING or worse (777 of 2,180; 512 of 1,382 since 2026-11-18). The verifier did not run a check in 18% of the verdicts (67 of 367) and in 31% since 2026-11-18 (65 of 209), which the engine counts as unverified.

Gaps: a result does not say which unit it reviewed (the feature folder is the work, the head is a commit), and the `polisher` findings are not read. Every result stores its `rows` (1 row in 618, 2 in 740, 3 in 48, 4 in 9), so the lens count of a change is known.

## Q3. Fix rounds by unit

The only record of a fix round is the `Review-Fix:` trailer, which `skills/role-chain/references/rounds.md` asks for and no hook enforces:

```bash
git log --format=%B | grep -c '^Review-Fix:'     # 21, of 4,216 commits
git log --format=%as --grep='^Review-Fix:' | sort | sed -n '1p;$p'   # 2026-12-05, 2026-12-12
```

Of the 21 fix commits, 17 are a first round and 4 a second round (their reviewed head is itself a fix commit); none is a third. The cap of two rounds was reached by 4 and never passed. They belong to `trysm-launch` (18 references), `trysm-cleanup` (6), `skills-odd-wording` (1) and `edd-rename` (1; a commit may name more than one head).

No commit carries the trailer before 2026-12-05, so earlier rounds are unmarked, and the git chain cannot stand in for the mark: of 778 reviewed heads, 355 have a WARNING or worse, and 255 of those were followed by a commit that is itself reviewed, but chains of 3 to 9 such steps appear, which the cap of two forbids, because a commit that follows is often the next change of the unit and not a fix.

Gaps: fix rounds before 2026-12-05, and the unit of a round (a result names the feature, not the unit). What would close it: the trailer on every fix commit, which is a rule to write, not a recording to add.

## Q4. How workflows and role chains end

Source: `~/.local/state/trysm/workflows/labdrian-sdd-overlay/` (144 workflow logs) and `~/.local/state/trysm/role-chains/labdrian-sdd-overlay/` (144 chains, 475 records).

```bash
W=~/.local/state/trysm/workflows/labdrian-sdd-overlay
wf() { find $W -name '*.jsonl' ! -name '*.memory.jsonl' -print0 | xargs -0 cat; }
wf | jq -r .kind | sort | uniq -c
wf | jq -r 'select(.kind=="closed") | .outcome' | sort | uniq -c
wf | jq -r '.observations[] | select(.status=="unavailable") | .capability' | sort | uniq -c
find ~/.local/state/trysm/role-chains/labdrian-sdd-overlay -name '*.json' -print0 | xargs -0 jq -r .status | sort | uniq -c
```

| Measure | Value |
|---|---|
| Events | created 144, started 144, stage_recorded 784, verified 137, closed 126, paused 16, resumed 7 |
| Closed | completed 121, abandoned 5 |
| Last event of a workflow | closed 126, paused 9, stage_recorded 9 (the last 18 are open; the log has no failure kind) |
| Observations | available 4,074; unavailable 1,358, all of one capability, `memory:procedural-skills` |
| Role-chain records | completed 462, interrupted 13 (7 chains); 2 of the 144 chains end on an `interrupted` record |
| `resume_reason` of the 13 | free text, 13 different values |

Findings that matter more than the counts:

1. **Nothing was recorded after 2026-11-25.** The last workflow event is `2026-11-25T17:59:52Z` and the last role-chain record is of that day; `bindings` stops there too, while `review-sweep` and `review-stop` go on (2026-12-12 and 2026-12-09). All the works of the playbook flow since then (`trysm-cleanup`, `remove-longterm-mem`, `trysm-ask-first`, `skills-approval-gate`, `trysm-launch`) have no workflow log and no role chain, so the question is answered only for the earlier flow (2026-09-30 to 2026-11-25, over all projects).
2. The 1,358 unavailable observations are all of one capability, `memory:procedural-skills`, which is `unavailable` in every observation of it (none `available`); they say nothing about health.
3. A failure cannot be told from a pause (the log has no such kind), and `resume_reason` is a sentence, so it can be counted but not grouped without reading it, which the report must not print.

## What the numbers justify (Proposed, for the owner to accept)

| Question | Proposal |
|---|---|
| Q1 | Keep and extend: a reader that adds the branch of each call, so cost by unit and by role per work comes from `telemetry/` and not from a script. Dollars only with the owner's price file. |
| Q2 | Keep: a reader of `edd/review-results/` for findings by severity, evidence and cause, and the verifier's verdicts, grouped by feature and by month from git. Cheap, and it has 714 recent results. |
| Q3 | Keep the count of the `Review-Fix:` trailer, grouped by round and feature; name that it starts on 2026-12-05. Do not infer rounds from the chain. |
| Q4 | Do not build a reader yet. The data ends on 2026-11-25 and the works of today leave none; the owner decides whether the workflow log is still part of the flow (that is a decision about the flow, not about telemetry), and the question is dropped or reopened after it. |

Order if accepted: U2 reads the reviews and the fix trailer (Q2, Q3, the data that is alive); U3 adds the branch join to the cost report (Q1); Q4 waits for the owner's answer. None of it adds recording (telemetry-3).
