# trysm

A harness for one developer who works with Claude Code: the playbook defines a change before it is built and records the decisions, and trysm adds agents that build and review it, a stored review for each commit, and hooks that check some of the steps (audit-2026-12-13-1, audit-2026-12-10-2). It is installed as the Claude Code plugin `trysm@trysm`, on top of the playbook plugin `playbook@playbook` (trysm-launch-10); from a clone, `trysm apply` deploys what the plugin does not carry (trysm-launch-39). Codex, opencode, Pi and Hermes are retired (playbook-v5-convergence-6, playbook-v5-convergence-7). Owner: labdrian-ai (audit-2026-12-13-1, trysm-launch-26).

## Open work

- [trysm-launch-gaps](works/trysm-launch-gaps/spec.md): closes what a stranger meets before the announcement (trysm-launch-gaps-1). U1 is merged (#838); U2 passed on v6.5.0; U3's own checks passed on a real run; its uninstall check was fixed (U4) and not yet run whole; pull request open; next: the owner's call on a last run, then the merge and `close`.
- [remove-longterm-mem](works/remove-longterm-mem/spec.md): delivered as U15 of trysm-cleanup (trysm-cleanup-8). Left: the owner runs the migration (remove-longterm-mem-4), then `close`.

## Closed works

Each spec's "Left open" holds what is left.

- [telemetry](works/telemetry/spec.md): `telemetry/` reports cost by role and unit, review yield and fix rounds from what is already recorded (telemetry-4, -6, -7).
- [trysm-cleanup](works/trysm-cleanup/spec.md): the aliases of the former name, the retired runtimes, the local branches, `odd/`, `openspec/` and the memory server of the earlier method are gone (tag `archive/pre-cleanup-history`; trysm-cleanup-1, -3, -8).
- [trysm-ask-first](works/trysm-ask-first/spec.md): the plugin carries the ask-first rule (trysm-ask-first-3); T7 misses its check ([report](works/trysm-ask-first/report.md)).
- [skills-approval-gate](works/skills-approval-gate/spec.md): an agent approves a skill under an `agent:` label (skills-approval-gate-1).
- [trysm-launch](works/trysm-launch/spec.md): the public launch as a Claude Code plugin, Linux only (trysm-launch-2, -45).
- [edd-rename](works/edd-rename/spec.md): the flow is Evidence-Driven Development, and `odd/review-*` became `edd/` with legacy reads (edd-rename-1, -2).
- [peer-benchmark](works/peer-benchmark/spec.md): defects against playbook and gentle-ai ([report](works/peer-benchmark/report.md)).
- [trysm-efficiency](works/trysm-efficiency/spec.md): measured first, then cut.
- [playbook-v5-convergence](works/playbook-v5-convergence/spec.md): converged with playbook v5.7.0.
- Closed without delivery (playbook-v5-convergence-7): Hermes runtime (tag `archive/hermes-runtime`) and review-efficiency (tag `archive/review-efficiency`).

## Pages

- [product.md](product.md): what the product does, for whom, and where its decisions live.
- [technology.md](technology.md): technology, versions, how a change is checked, versioning and delivery.
- [skills.md](skills.md): what the agent uses to build this repository.
- Decisions of the playbook: [works/](works/).

Last audit: 2026-12-13, after work telemetry. Contradictions: 3, 3.
