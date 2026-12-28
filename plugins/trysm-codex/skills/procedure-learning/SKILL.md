---
name: procedure-learning
description: "Trigger: learn from the works, repeated failure recovery, before audit-learning. Proposes a rule for a failure recovered the same way in two works."
license: MIT
metadata:
  author: labdrian-ai
  version: "1.0"
---

`<plugin>` stands for the folder of the trysm plugin, two folders above the folder of this SKILL.md, whose path Codex gives; write that absolute path in its place in commands. `trysm` in a command is `<plugin>/bin/trysm`: Codex does not put it on the PATH.

## Activation Contract

Run before `audit-learning` when the owner asks to learn from the works.

## Hard Rules

- Propose, and write what you propose (a rule line, a gotcha, or a skill written with `skill-creator`) only after the owner says yes, unless the project's `AGENTS.md` says the agent accepts what this skill proposes (procedural-memory-13). The proposals `audit-learning` makes itself stay the owner's.
- Where the project has a `skills.registry.yaml`, approve a skill you wrote or changed with `trysm skills approve --id <id> --approver agent:<name> --source-root skills` after reading every file of it; with no such file there is no approval to record.
- Keep no record of its own: no list of candidates, no count, no level, no threshold; a repetition is two works saying it (step 2).
- `<wiki>` is the wiki folder of the project: run `sh -c '. "<plugin>/scripts/wiki-dir.sh"; wiki_dir .'` from the project's root to read its path, and use that path wherever `<wiki>` appears. Find repetitions only inside `<wiki>/works/`. Outside it, read `AGENTS.md` files and the skills only to check whether a piece already covers a repetition, and memory only for hints (step 2). A memory entry is never evidence.
- Write the mark `Learned: <YYYY-MM-DD>` only in step 5, never when it hands over to `audit-learning`, which writes it at its step 6 (procedural-memory-8).

## Decision Gates

| What repeats | What to propose |
|---|---|
| The same failure recovered the same way | A rule line, or a gotcha of the skill that covers its procedure |
| A procedure found only in a "Left open by the review of U<n>" section | A skill, written with `skill-creator` |
| Already covered by a piece | Adjusting that piece instead of a new one |

## Execution Steps

1. List the pending works as step 1 of `audit-learning` does (no `Learned:` line in `spec.md`). With none pending, say so in one line and stop.
2. Run the reading in a subagent; its brief is the paths of the pending works and `references/reading.md`, and it returns only and writes nothing.
3. Drop a pair whose quotes do not say the same thing; leave other kinds to `audit-learning`.
4. Propose each pair by the rows above and show it. Ask the owner for each one, one at a time, and write only what they accept; where the project's `AGENTS.md` lets the agent accept, write it without asking. Record each answer as step 5 of `audit-learning` records an answer.
5. Decide the end first: it ends here only when the owner said to stop after it or `audit-learning` is not available; otherwise hand over and mark nothing. Ending here, mark each pending work whose `spec.md` and `decisions.md` the reading reports it read in full: write one line `Learned: <YYYY-MM-DD>` under the `Status:` line of its `spec.md`, or under the title when it has none, only when that `spec.md` has no `Learned:` line, never a second one and never changing one. Then run `sh "<plugin>/scripts/check-wiki.sh" <wiki>` and fix what it lists; with no such script, say the check did not run.

## Output Contract

Each finding: kind, IDs, quotes, proposal, target, what was written; then hand over to `audit-learning`, or, when it ends here, name the works marked `Learned:` and say `audit-learning` no longer reads them in full.
