# trysm

A harness for one developer who works with Claude Code: the playbook defines a change and records its decisions; trysm adds agents that build and review it, a stored review for each commit, and hooks that check some steps (audit-2026-12-13-1, audit-2026-12-10-2). It installs as the Claude Code plugin `trysm@trysm` on top of `playbook@playbook` (trysm-launch-10); from a clone, `trysm apply` deploys what the plugin does not carry (trysm-launch-39). Codex, opencode, Pi and Hermes are retired (playbook-v5-convergence-6, -7). Owner: labdrian-ai (audit-2026-12-13-1, trysm-launch-26).

## Open work

- [trysm-announce](works/trysm-announce/spec.md): LinkedIn post (trysm-announce-8), posted 2026-12-15; next, answer its reports on 2026-12-29 (U4).
- [procedural-memory](works/procedural-memory/spec.md): the skill `procedure-learning` is added and the September skill that counted candidates in memorycard is retired (procedural-memory-1, -4). Resumed on 2026-12-16 with `main` merged in (procedural-memory-12); next, the merge of #815, which is the owner's (U10, U11).

## Closed works

In [works/README.md](works/README.md), newest first; each spec's "Left open" holds what is left (audit-2026-12-16-3).

## Pages

- [product.md](product.md): what the product does, for whom, and where its decisions live.
- [technology.md](technology.md): versions, how a change is checked, delivery.
- [skills.md](skills.md): what the agent uses to build this repository.

Last audit: 2026-12-16, after work builder-guard-fail-closed. Contradictions: 3, 3.
