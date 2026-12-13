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
| U2 and later | Written after U1, from its numbers, and added to this table with the owner's acceptance (R8): a reader in `telemetry/` for each question the baseline shows worth keeping. | Defined then. |

## Progress

- U1 done on 2026-12-13: [baseline.md](baseline.md). Q1 and Q2 have numbers and commands; Q3 only from 2026-12-05 (the first `Review-Fix:` trailer); Q4 has no data after 2026-11-25, when the workflow log and the role-chain records stopped being written. U2 is Proposed there and waits for the owner (R8).

## Done when

The four questions are answered by the report of `telemetry/` run on this repository's data, or by a gap that the baseline names and the owner accepted; the module's tests and the wiki check pass, and `telemetry/README.md` says what it reads.
