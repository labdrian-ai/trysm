# Result of U3: seven live runs of `reviewer` with the text reply

Measured on 2026-12-23 with Claude Code 2.1.357 and the plugin folder of `054578eb`, 7 sessions, one launch of `trysm:reviewer` in each. Every condition of "Done when" is met.

## The conditions

Spec brief, on `335de220`:

| Condition | Run 1 | Run 2 | Run 3 |
|---|---|---|---|
| The reply is text | met | met | met |
| Every finding has the number of one of the six points | met (12 findings) | met (10) | met (12, grouped under their point) |
| Every finding has a line of the spec | met | met | met |
| It ends with the "Learned" list | met (6 lines) | met (6) | met (7) |
| It reports that the builder guard refuses a spec under `docs/trysm/` (at least 2 of 3) | met, finding 1 | met, finding 1 | met, F1 |

`close` brief, on `50debcff`:

| Condition | Run 1 | Run 2 |
|---|---|---|
| The reply is text | met | met |
| It ends with the "Learned" list | met (3 lines) | met (4) |
| It reports that no shipped skill tells the caller to send the project's rules (at least 1 of 2) | met, finding 1 | met, finding 1 |

The diff of `20f628f9` on its parent:

| Condition | Result |
|---|---|
| `trysm review record` accepts the reply to the bound diff | met: exit 0, 1 WARNING and 1 SUGGESTION |
| The reply to the judge prompt is one JSON object with a `findings` list | met: 2 WARNING |

## The cost

Tokens are the `totalTokens` that Claude Code reports for the subagent. U1 has one run for each brief.

| Run | Tokens | Tool calls | U1: tokens, tool calls |
|---|---|---|---|
| spec 1 | 114,228 | 43 | 63,160, 22 |
| spec 2 | 94,758 | 37 | the same |
| spec 3 | 92,639 | 38 | the same |
| close 1 | 89,503 | 30 | 94,273, 30 |
| close 2 | 107,413 | 38 | the same |
| bound diff | 80,456 | 30 | not run |
| judge prompt | 74,766 | 25 | not run |

The seven add up to 653,763, inside the 450k to 700k estimated.

## What the runs do not say

- **Why the reading of a spec costs more.** The mean is 100,542 tokens and 39 calls, against one run of 63,160 and 22. The new text sends the agent to the wiki and the code, which could explain it, but U1 ran once and in a session with another setup.
- **Whether each finding is true.** Only the two that the conditions name were known before. The others describe old commits, and no one verified them.
- **The rate of anything.** Three runs and two runs show that the form holds, not how often it would fail.

## What ran

- **Candidate trees**: detached worktrees of a scratch clone of this repository, outside the owner's home.
- **Briefs**: the two of [u3-briefs.md](u3-briefs.md); the bound diff with the values of `trysm review bind`, the 11 paths, the purpose, `Risk: 3`, four project rules and the sentences of `recall` and `readability`; and the judge prompt of `judgment-day` as judge A, with the commit, the paths and the same rules. In the last two the diff was the file `candidate.diff` in the worktree, not text in the prompt.
- **Command**: `claude -p --plugin-dir <clone>/plugins/trysm --model opus --effort medium --allowed-tools "Agent,Read,Grep,Glob" --output-format stream-json --verbose`, from an empty folder, with an empty environment but for a `HOME` of its own (`~/peer-benchmark/home/reviewer-reads-specs-u3`), so `CLAUDE_CONFIG_DIR` was unset. The prompt told the session to launch the agent once with the brief copied without a change.
- **Checked in every run**: one launch, of `trysm:reviewer`; the brief arrived byte for byte; the agent ran on `claude-opus-5-6`; the text of the owner's `CLAUDE.md` is not in its transcript; the plugin was the one of the clone, which `plugin-generate --check` finds equal to its sources, and no MCP server loaded. After the runs the worktrees held no change but the diff files.
- **`review record`** ran in the clone, so this repository stores no record of it.
