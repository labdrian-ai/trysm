# lighter-role-agents

Status: Accepted on 2026-12-23 (lighter-role-agents-2).

Type: feature on the project's technology; no new technology and no new skill.

Delivery: a `feat/*` branch, a pull request, a merge commit to `main` with CI green (audit-2026-11-25-3).

## What and why

The owner asks how to improve trysm with what is new in Claude Code (2026-12-23, version 2.1.357). Two fields of an agent file are not used by the four roles that `engine/agentgen` generates:

- `effort`: the level the agent runs at, whatever the session's level is. The table of the roles already says `medium` for the four, by the owner's tiers, but it is written in no file, because the comment says that the Claude file takes none. It does now ([sub-agents](https://code.claude.com/docs/en/sub-agents.md), read 2026-12-23). Without it, a role that runs on the session's model takes the level of the session, so a session raised to `xhigh` raises its reviews too. A role on another model runs at the default of its model, `medium` on Opus 5.6 and Sonnet 5.6, so in a session at the default level this field changes nothing.
- `omitClaudeMd`: the agent starts without the user's, the project's and the local `CLAUDE.md`. Here they weigh about 6.5k tokens (`/context`, 2026-12-21), read again at every call. The median call of `trysm:reviewer` in `~/.claude` reads 40k and that of `trysm:verifier` 18k (`telemetry report`, 2026-12-23; 171 and 10 calls).

After this work the four roles say `effort: medium`, and `reviewer` and `verifier` start without the `CLAUDE.md` files. `review launch` already runs its reviewer that way (`--setting-sources ""`, `engine/review/claudeprint`), so the change brings the agent in line with it.

## Known cost

- `reviewer` no longer sees the project's rules: a rule that a review has to check goes in the brief.
- `verifier` has `Bash`, and no longer reads the owner's rule on shell tools (rg and not grep); the owner's hook still denies the forbidden ones, and each denial costs a call. U1 counts them, and U2 leaves `omitClaudeMd` out of `verifier` if its runs read more context with it than without it.

## Out of scope

- `builder` and `sweeper` keep the `CLAUDE.md` files: they write code and need the project's rules.
- The agent `auditor`, which already omits them and names no model; the models of the roles; `maxTurns`, `autoCompactWindow` and the other fields.
- Mods, `claude plugin eval` and a benchmark of trysm on the 5.6 models (offered on 2026-12-23, lighter-role-agents-1).

## Units

| # | Unit | Check | State |
|---|---|---|---|
| U1 | Baseline. The same brief is given to `trysm:reviewer` (a commit whose stored review has a confirmed finding) and to `trysm:verifier` (two named checks and one finding id), launched by the Agent tool from a session of this repository with the plugin loaded from a folder: 3 runs each with the agent files of today and 3 with the new fields, in a scratch copy of the plugin. The session runs at `xhigh`, and a hook in the scratch copy records the `effort.level` that each agent runs at. No product code is committed. | `baseline.md` holds, for each run: the model, the effort level the hook read, the context of the first call, the calls, the total context, the denied commands, and whether the confirmed finding or the verdict came back. | Done 2026-12-23: [baseline.md](baseline.md) |
| U2 | `engine/agentgen` writes `effort` in the four roles and `omitClaudeMd: true` in the roles that U1 supports (both, `reviewer` and `verifier`), `ClaudeInstructions` accepts the new keys, the stale comment of `roles.go` and `docs/development.md` say what is written, and the agent files of `agents/` and of the plugin are generated again. | A test fails before the change and passes after it for the exact frontmatter of the four roles; `gadu-generate --check`, `plugin-generate --check` and `claude plugin validate` pass; `go test ./...` in `engine/` passes; one live run of each changed role from the built plugin shows `medium` in a session at `xhigh`. | Open |

## Done when

U2 is met, and over the 3 runs of U1 the mean of the context of the first call of each role that omits the files is lower than today's by at least 5k tokens, its mean total context is lower too, and the confirmed finding or the verdict comes back in no fewer runs than today. A role that misses this keeps its `CLAUDE.md` files, and the spec says so. Three runs show a large loss, not a small one: the report says it.

## Note for trysm-productivity

`opus` and `sonnet` moved to 5.6 with Claude Code 2.1.354, and most of the baseline of `trysm-productivity` was read on earlier models: its U4 has to give the model of each run, since a difference can come from the model and not from the cut.
