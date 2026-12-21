# Skills for building this repository

These are the skills and tools the agent uses to build this repository, not the skills the product ships (those are in `skills/` and `skills.registry.yaml`).

| Job | Tool |
|---|---|
| Structure, call flow, impact | CodeGraph (`codegraph_explore`), only where the Claude instance has it; the playbook instance (`~/.claude-instances/playbook`) does not (audit-2026-11-25-7) |
| Memory across sessions | memorycard (MCP) for sessions and learnings; decisions and open work stay in the wiki and its works (audit-2026-11-27-2); Engram is frozen read-only and the memory server of the earlier method is removed (trysm-cleanup-8) |
| Procedural memory: learn from the works | The skill `procedure-learning` in `skills/`, run before `audit-learning`: it proposes a rule for a failure recovered the same way in two works, or a skill for a procedure left only in "Left open by the review" sections, and writes it after the owner's yes, or as the agent where the project's `CLAUDE.md` says so, as this one's does (procedural-memory-7, -13); `audit-learning` does the rest and writes `Learned:`, unless `procedure-learning` ends without handing over and writes it itself (procedural-memory-8). A memory search, when loaded, gives only hints (procedural-memory-1, -3) |
| Define, close, audit | skills `define`, `close`, `audit`, from the plugin `playbook` in this instance until U8 of trysm-standalone, and `trysm:` after it; `release` is available but unused here, since `Versioning:` is never (audit-2026-11-27-1) |
| Feature work in progress | `docs/playbook/works/<work>/spec.md` and `decisions.md`; `odd/tasks/` was deleted (trysm-cleanup-3) |
| Build a risky unit | `Build mode: builder`: the agents `builder`, `sweeper`, `reviewer` and `verifier`, generated from `roles/` (playbook-v5-convergence-8). They exist as `trysm:<role>` where the plugin is enabled, which `trysm apply` then leaves out (trysm-launch-39), and otherwise where `apply` deploys them, `~/.claude/agents/`; a Claude instance with its own config directory and no `agents/`, as the playbook instance, has only the plugin's agents `auditor`, `builder` and `reviewer`, of which `builder` and `reviewer` build (skills-approval-gate-4) |
| Measure tokens, time and hook latency | `tools/session-baseline` (`sessions`, `hooks`), run by hand and not deployed; numbers in [baseline.md](works/trysm-efficiency/baseline.md) (trysm-efficiency-2, trysm-efficiency-3) |
| Package trysm as a Claude Code plugin | The skill `trysm-plugin` in `skills/`, with its facts and their sources in `references/plugin-facts.md` (trysm-launch-14) |
| Search the code broadly | The agent `Explore`, installed by `trysm apply` from `agents/Explore.md` on haiku, read-only (trysm-efficiency-9); in an instance without it, Claude Code's built-in `Explore` answers (audit-2026-12-01-2) |

The plugin `trysm` carries the playbook layer, copied from andresfrei/playbook v5.11.5 (trysm-standalone-1, which replaces playbook-v5-convergence-2); the owner's instance still has the upstream plugin until U8 of trysm-standalone. The layer defines, closes and audits work; `odd/` and `openspec/`, the project's earlier method, are deleted from the tree and kept at the tag `archive/pre-cleanup-history` (trysm-cleanup-3, audit-2026-12-10-5).
