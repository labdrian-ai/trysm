# trysm

A harness for one developer who works with Claude Code: the playbook defines a change before it is built and records the decisions, and trysm adds agents that build and review it, a stored review for each commit, and hooks that check some of the steps (audit-2026-11-25-2, audit-2026-12-10-2). It is installed as the Claude Code plugin `trysm@trysm`, on top of the playbook plugin `playbook@playbook` (trysm-launch-10); from a clone, `trysm apply` deploys what the plugin does not carry (trysm-launch-39). Codex, opencode, Pi and Hermes are retired (playbook-v5-convergence-6, playbook-v5-convergence-7). Owner: labdrian-ai (audit-2026-11-25-2, trysm-launch-26).

## Open work

- [remove-longterm-mem](works/remove-longterm-mem/spec.md): delivered as U15 of trysm-cleanup (trysm-cleanup-8). Left: the owner runs the migration (remove-longterm-mem-4), then `close`.
- [telemetry](works/telemetry/spec.md): accepted (telemetry-5). Cost and flow health, for the owner, from what is already recorded. U1 ([baseline](works/telemetry/baseline.md)), U2 (`telemetry reviews`) and U3 (the branch join in `telemetry report --works`) are done. The workflow log question is closed (telemetry-7). Left: the push of the local branches, then `close`. Open for the owner: whether the workflow log is still part of the flow (question 4 waits on it).

## Closed works

Each spec's "Left open" holds what is left.

- [trysm-cleanup](works/trysm-cleanup/spec.md): the aliases of the former name, the retired runtimes, the local branches, and `odd/` and `openspec/` (tag `archive/pre-cleanup-history`) are gone, and the memory server of the earlier method is removed (trysm-cleanup-1, -3, -8).
- [trysm-ask-first](works/trysm-ask-first/spec.md): the plugin carries the ask-first rule (trysm-ask-first-3), released in v4.4.0 although T7 does not meet its check (trysm-ask-first-4; [report](works/trysm-ask-first/report.md)).
- [skills-approval-gate](works/skills-approval-gate/spec.md): an agent approves a skill under an `agent:` label (skills-approval-gate-1, -2).
- [trysm-launch](works/trysm-launch/spec.md): the public launch as trysm, a Claude Code plugin, Linux only (trysm-launch-2, -45). The former name's aliases are dropped (trysm-launch-3, U3 of trysm-cleanup).
- [edd-rename](works/edd-rename/spec.md): the flow is Evidence-Driven Development, and `odd/review-*` became `edd/` with legacy reads (edd-rename-1, -2).
- [peer-benchmark](works/peer-benchmark/spec.md): defects against playbook and gentle-ai ([report](works/peer-benchmark/report.md)).
- [trysm-efficiency](works/trysm-efficiency/spec.md): measured first, then cut.
- [playbook-v5-convergence](works/playbook-v5-convergence/spec.md): converged with playbook v5.7.0, Claude Code only.
- Closed without delivery (playbook-v5-convergence-7): Hermes runtime (tag `archive/hermes-runtime`) and review-efficiency (tag `archive/review-efficiency`).

## Pages

- [product.md](product.md): what the product does, for whom, and where its decisions live.
- [technology.md](technology.md): technology, versions, how a change is checked, versioning and delivery.
- [skills.md](skills.md): what the agent uses to build this repository.
- Decisions of the playbook: [works/](works/).

Last audit: 2026-12-12, after work trysm-cleanup. Contradictions: 6, 6.
