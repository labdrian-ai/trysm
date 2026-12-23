# lighter-role-agents

Status: Accepted on 2026-12-23 (lighter-role-agents-2); closed on 2026-12-23, delivered by the pull request of `feat/lighter-role-agents` (#861, released as 7.3.0); open again on 2026-12-23 for U3 (audit-2026-12-23-3), and closed on 2026-12-23 with U3 done, delivered by the pull request of `docs/audit-2026-12-23`.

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
| U2 | `engine/agentgen` writes `effort` in the four roles and `omitClaudeMd: true` in the roles that U1 supports (both, `reviewer` and `verifier`), `ClaudeInstructions` accepts the new keys, the stale comment of `roles.go` and `docs/development.md` say what is written, and the agent files of `agents/` and of the plugin are generated again. | A test fails before the change and passes after it for the exact frontmatter of the four roles; `gadu-generate --check`, `plugin-generate --check` and `claude plugin validate` pass; `go test ./...` in `engine/` passes; one live run of each changed role from the built plugin shows `medium` in a session at `xhigh`. | Done 2026-12-23: `50debcff`, fix round `a0ada460`; see "Result of U2" |
| U3 | The shipped skills that say what to send `reviewer` also name the project's rules: `skills/role-chain/SKILL.md` (section Binding, the line of `review bind`; also the rules the commands of `verifier` must follow) and `skills/close/references/steps.md` (step 2). The search of this check found two more, which get the same (lighter-role-agents-5): the judge prompt of `skills/judgment-day/references/prompts-and-formats.md`, and the reading of a spec in `skills/define/references/steps.md`. The plugin copies are generated again and the four skills approved. | A test that pins the four texts fails before the change and passes after it; `plugin-generate --check`, `trysm skills validate` and `go test ./...` in `engine/` pass; a search of `skills/` for `reviewer` finds no other text that lists what its brief holds without the rules. | Done 2026-12-23: `20f628f9`, fix round `22e4582a`; see "Result of U3" |

## Done when

U2 is met, and over the 3 runs of U1 the mean of the context of the first call of each role that omits the files is lower than today's by at least 5k tokens, its mean total context is lower too, and the confirmed finding or the verdict comes back in no fewer runs than today. A role that misses this keeps its `CLAUDE.md` files, and the spec says so. Three runs show a large loss, not a small one: the report says it.

## Result of U2

- Live run, Claude Code 2.1.357, one session per role at `--effort xhigh`, from a copy of the built plugin of `50debcff` with one more hook that logs `agent_type` and `effort.level`: the session read `xhigh` and each of `builder`, `sweeper`, `reviewer` and `verifier` read `medium`, in its tool call and at its stop. The fix round changed two descriptions and no field, so the run was not repeated.
- `omitClaudeMd` is in `reviewer` and `verifier`: both meet "Done when" with the numbers of U1.
- `CLAUDE_CODE_EFFORT_LEVEL`, when set, wins over the field ([sub-agents](https://code.claude.com/docs/en/sub-agents.md), read 2026-12-23).
- Stored reviews in `edd/review-results/lighter-role-agents/`: `50debcff5ab6-2` (`sonnet`, blind) and `-3` (`opus`) left one WARNING, that no text an install loads told the parent to send the project's rules to an agent that no longer reads them. The fix round put it in the descriptions of `reviewer` and `verifier` and closed the four suggestions; its review, `a0ada460c5a8-2`, left one suggestion.

## Result of U3

- Five texts name the project's rules: the four of the unit and the fix-round brief of `skills/role-chain/references/rounds.md`, which the first review found (`20f628f98cd6-2` F1). `TestTheBriefsOfTheAgentsThatReadNoClaudeMdNameTheProjectRules` pins them in `skills/` and in the plugin.
- Stored reviews in `edd/review-results/lighter-role-agents/`: `20f628f98cd6-2` (`opus`) and `-3` (`sonnet`, blind) left no CRITICAL; the fix round closed what the unit introduced and the missing text, and its review is `22e4582a74d6-3`.
- The suggestion `a0ada460c5a8-2` F1 is closed: `CHANGELOG.md` and the comment of `omitClaudeMd` also name the rules the verifier's commands must follow.

## Left open

- Done by [reviewer-reads-specs](../reviewer-reads-specs/spec.md): `20f628f98cd6-3` F4 (WARNING, pre-existing) and `-2` F3: `skills/define/references/steps.md` gives `reviewer` a spec with no diff and says that "its own text says what it reads and reports", but `agents/reviewer.md` describes only a diff with its hashes and replies with one JSON object, with no "Learned" list and no list of statements not checked. The reading of a spec needs a mode in the agent, or a brief that carries it.
- `22e4582a74d6-3` F1 (SUGGESTION): the comment of `DiffLimitBytes` in `engine/review/review.go` quotes "up to 150 KB" from `role-chain`, which now says "≤150 KB". Same limit.
- `bin/trysm gadu-generate` runs the installed engine, so on a branch that changes `engine/agentgen` it writes the old files and says "written". Until the engine is installed again, generate with `OVERLAY_DIR=<repo> go run ./cmd/ gadu-generate` from `engine/`.

## Note for trysm-productivity

`opus` and `sonnet` moved to 5.6 with Claude Code 2.1.354, and most of the baseline of `trysm-productivity` was read on earlier models: its U4 has to give the model of each run, since a difference can come from the model and not from the cut.
