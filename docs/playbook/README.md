# trysm

A harness for one developer who works with Claude Code: the playbook defines a change before it is built and records the decisions, and trysm adds agents that build and review it, a stored review for each commit, and hooks that check some of the steps (audit-2026-12-13-1, audit-2026-12-10-2). It is installed as the Claude Code plugin `trysm@trysm`, on top of the playbook plugin `playbook@playbook` (trysm-launch-10); from a clone, `trysm apply` deploys what the plugin does not carry (trysm-launch-39). Codex, opencode, Pi and Hermes are retired (playbook-v5-convergence-6, playbook-v5-convergence-7). Owner: labdrian-ai (audit-2026-12-13-1, trysm-launch-26).

## Open work

- [trysm-announce](works/trysm-announce/spec.md): one LinkedIn post (trysm-announce-8); image and caption accepted (trysm-announce-11); next, the owner posts it (U3).

## Closed works

Each spec's "Left open" holds what is left.

- [trysm-first-use](works/trysm-first-use/spec.md): five frictions of a new user are fixed, in the unit-id guard, the role chain and a builder-mode line at session start (trysm-first-use-1, -2, -4); pull request 844 awaits the merge.
- [remove-longterm-mem](works/remove-longterm-mem/spec.md): the earlier memory server is removed and this machine migrated (remove-longterm-mem-1, -4).
- [trysm-launch-gaps](works/trysm-launch-gaps/spec.md): what a stranger meets first.
- [telemetry](works/telemetry/spec.md): reports cost by role and unit, review yield and fix rounds from what is recorded (telemetry-4, -6, -7).
- [trysm-cleanup](works/trysm-cleanup/spec.md): former aliases, retired runtimes, old branches, `odd/` and `openspec/` are gone (tag `archive/pre-cleanup-history`; trysm-cleanup-1, -3, -8).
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

Last audit: 2026-12-13, after work telemetry. Contradictions: 3, 3.
