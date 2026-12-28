# Steps of `audit-learning`

1. List the works under `<wiki>/works/` that have a `spec.md`, leaving out only the folders of an audit, named `audit-<YYYY-MM-DD>` such as `audit-2026-11-24` (audit-decided-5); a work whose name starts with `audit-` but is not a date, such as `audit-decided`, is a work like any other. A work is pending while its `spec.md` has no line `Learned:`. A work with no `spec.md`, in the older format, and `history/` are history: never pending, only searched with `git grep` (cross-work-learning-14). When none is pending, say so in one line and stop.
2. Run a subagent to read, so the files stay out of the conversation; it does not see the conversation, so give it everything below. Brief:
   - Read in full the `decisions.md` of each pending work: list their paths.
   - Note the subjects they touch, then search the other works for them with `git grep -n -i "<subject>" -- <wiki>/works`, reading only the lines it finds.
   - Signals: the owner's words in the column "Their words", a decision whose cell starts with "Replaced by" or "Replaces", and the reviewer's findings recorded in a work.
   - Return each subject that appears in two different works, at least one of them pending, as: the kind (the same answer to the same question, the same correction, the same procedure of several steps, a repeated task with long output or one a cheaper model can do, the same subject replaced twice), the two IDs, the quote of each, and any line of `CLAUDE.md`, `.claude/rules/`, or a skill that already covers it. For a line of `CLAUDE.md` or `.claude/rules/`, also return its date, the one written in the line or else the date of the decision whose ID the line names (find that ID's row with `git grep -n "<ID>" -- <wiki>/works`), or "no date" when it has neither; and the date of each of the two decisions. Nothing else.
3. Check each repetition it returns against the quoted lines, and drop any whose quotes do not say the same thing. For each one left, choose the proposal:

   | What repeats | What to propose |
   |--------------|-----------------|
   | The same answer to the same question | A delegation, one line in the project's `CLAUDE.md` (R6) |
   | The same correction by the owner | A rule in `AGENTS.md`, in the folder of that part of the code when it holds for one part of it |
   | The same procedure of several steps | A skill, written with `skill-creator` |
   | A repeated task with long output, or one a cheaper model can do | An agent |
   | The same subject replaced twice | No tool: a warning for `define`, recorded as a decision, that the subject is unstable |

   When a piece already covers it, propose adjusting that piece instead of a new one, except for a line that did not hold, below. A piece that holds for this project only stays in the project; one that holds for any project goes to trysm (R16).

   A line that did not hold (rule-promotion-4): a correction that repeats, covered by a line of `CLAUDE.md` or `.claude/rules/` whose date is before the date of the later of the two decisions, so the correction was made again after the line was written. Compare the dates the subagent returned. A covering line with "no date" is not judged: propose adjusting it as above, and name it in the output as skipped. For a line that did not hold, propose no second line of text, not even a reworded one; propose by what the line covers:

   | What the line covers | What to propose |
   |----------------------|-----------------|
   | A command or a path that a permission rule could match | Nothing to write: a decision with the counts and the rule the line states |
   | A question or a step that a rule or a skill of trysm makes | Nothing to write: a decision with the counts that names the plugin's rule as the cause, since a line of `CLAUDE.md` lost to the plugin's rule before (clean-sessions-switch-1). Do not offer `suggest` (user-suggestions-1, rule-promotion-3) |
   | Neither | Nothing to write: a decision with the counts and "cause not known" |

   The counts here are the two decisions, their dates, and the line's date. Never an `allow` rule and never a hook for this.
4. Show one proposal at a time: the kind, both IDs with their quotes, the exact line or the piece's name and job, where it goes, and your recommendation. For a line that did not hold, show the line, its date, and the dates of the decisions; and the decision to record, with its counts and cause. Stop and wait.
5. Write each proposal the owner accepts; for a skill or an agent, write it with the owner on the yes. Record each answer, yes or no, as a decision with the owner's words: in the open work's `decisions.md`, or in `<wiki>/works/audit-<date>/decisions.md` when none is open.
6. Write `Learned: <date>` in each pending work's `spec.md`, under the line `Status:`, or under the title when it has none, whether or not anything was proposed. Run `sh "${CLAUDE_PLUGIN_ROOT}/scripts/check-wiki.sh" <wiki>` and fix what it lists.
