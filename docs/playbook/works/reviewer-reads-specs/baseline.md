# What `reviewer` returns today for a spec and for `close`

Read on 2026-12-23 with `trysm:reviewer` of plugin 7.3.0 (`opus`, effort `medium`), one run for each brief, so it shows the shape of the reply and not a rate of findings. Each run read a detached worktree at the commit of its input, `335de220` and `50debcff`.

| | Brief of `define` step 8 | Brief of `close` step 2 |
|---|---|---|
| Input | `spec.md` and `decisions.md` of trysm-standalone as accepted (`335de220`), and four project rules | `spec.md` of lighter-role-agents, the diff of `50debcff`, and four project rules |
| Reply | the JSON object of a diff review | the same |
| `candidate` | three empty strings | "not provided in the prompt" three times |
| `inspection.status` | `incomplete`, because there is no diff | `completed` |
| Findings | 10: 7 WARNING, 3 SUGGESTION, all with `causal_disposition` `unknown` | 1 WARNING, the one the stored review of that commit also found |
| Severity | capped: "F1, F2 and F3 [...] deserve CRITICAL if the diff creates this spec" | as in a stored review |
| "Learned" list | none | none |
| Statements on outside technology not checked | one line in `evidence` that names no statement | not asked |
| Subagent tokens, tool calls | 63,160, 22 | 94,273, 30 |

## What it means

- The reading is good and the form is wrong. In the spec it found what the work met later: the builder guard that refuses `docs/trysm/` (it became U6b, trysm-standalone-24), and the search of U6 that could not give its stated result (trysm-standalone-20, -21). It missed the 11 entries of `ask`, which were 13: that needs the source of playbook, outside the path it was given.
- `define` step 8 cannot do three of the things it says with this reply: write the "Learned" lines, take each outside statement not checked, and trust the severity.
- `trysm review record` refuses both replies, since their hashes are not those of a bound review. Neither skill asks to record them.

## Cause

`define` and `close` were copied from playbook v5.11.5, and its agent `reviewer` was not (trysm-standalone-2). The agent of that tag has two modes, "A change with its diff" and "A spec with no diff", and ends both with the "Learned" list ([source](https://github.com/andresfrei/playbook/blob/v5.11.5/plugins/playbook/agents/reviewer.md), MIT, read 2026-12-23). Its spec mode reports six points: a decision the spec does not carry; a shared page or a rule it contradicts; a false statement about the repository; a unit whose check cannot be run or does not test its result; two statements that contradict each other, or a unit that needs what no unit builds; and a statement on outside technology with no link and date, reported as not checked.
