# trysm

A harness for one developer who works with Claude Code: it defines a change and records its decisions, adds agents that build and review it, a stored review for each commit, and hooks that check some steps (audit-2026-12-13-1, audit-2026-12-10-2). It installs as the Claude Code plugin `trysm@trysm`, alone (trysm-standalone-1); from a clone, `trysm apply` deploys what the plugin does not carry (trysm-launch-39). Codex, opencode, Pi and Hermes are retired (playbook-v5-convergence-6, -7). Owner: labdrian-ai (audit-2026-12-13-1, trysm-launch-26).

## Open work

- [trysm-standalone](works/trysm-standalone/spec.md): trysm without playbook, accepted 2026-12-19, on the branch `feat/trysm-standalone` (one pull request for the whole work); released as 7.1.0, all units done; next, `/trysm:close trysm-standalone` in a clean session, on `feat/trysm-standalone-close` (PR #858); #857 merged.
- [trysm-announce](works/trysm-announce/spec.md): LinkedIn post (trysm-announce-8), posted 2026-12-15; next, answer its reports on 2026-12-29 (U4).

## Closed works

In [works/README.md](works/README.md), newest first; each spec's "Left open" holds what is left (audit-2026-12-16-3).

## Pages

- [product.md](product.md): what the product does, for whom, and where its decisions live.
- [technology.md](technology.md): versions, how a change is checked, delivery.
- [skills.md](skills.md): what the agent uses to build this repository.

Last audit: 2026-12-16, after work builder-guard-fail-closed. Contradictions: 3, 3.
