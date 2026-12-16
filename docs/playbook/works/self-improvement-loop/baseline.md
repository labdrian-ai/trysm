# Baseline of self-improvement-loop (U1)

Counted on 2026-12-15, from the `decisions.md` files, `CLAUDE.md` and git as they stand on that day, with no new recording (telemetry-3). Result: **13 rules of the loop; 1 has a clear recurrence (rule 1) and 2 have at least one clear or boundary one (rules 1 and 8)**; the other 11 have 0 (see "How far 0 reaches").

## What is counted

- A rule of the loop (spec, "Definitions"): a line of `CLAUDE.md` or a file of `.claude/rules/` that a `decisions.md` row, written by a pass of `audit-learning`, names as its source. Its date is the date of that row. Two kinds of row are taken as written by that pass (self-improvement-loop-5): a row whose decision starts "audit-learning:", and the six rows of `audit-2026-12-12` that commit `73d2514f` records as "the audit-learning decisions".
- A recurrence (spec, "Definitions"): a row of another work, dated after the rule, in which the owner is asked what the rule says not to ask, or gives again the correction the rule states, and answers as the rule does. Quoted on both sides. Two kinds (self-improvement-loop-6):
  - **Clear**: (a) the row names, in its text or in "Offered and not chosen", an option the rule excludes; (b) the owner's words choose the rule's answer; (c) the whole subject of the row falls inside the rule's sentence.
  - **Boundary**: (a) and (b) hold, but (c) holds only in part, or the scope of the work is arguable.
  - A row where (a) or (b) fails, such as a plain acceptance of a spec with no offered option about the rule, is not counted.
- Not recurrences: the rule rows themselves and the rows that amend a rule (`audit-2026-12-12-4`, `-5`); a row of `agent (delegated)` that applies a rule; a row dated on the rule's own day ("after" is strict).

## Commands

The rules:

```
grep -HE '\| audit-learning: ' docs/playbook/works/*/decisions.md          # 11 rows
git show 73d2514f -- docs/playbook/works/audit-2026-12-12/decisions.md      # 6 rows: -4 to -9
```

The candidates, from the root of the repository; the first pattern is the rule's day plus one, and the last `grep -v` leaves out the work that holds the rule row:

```
grep -HE '^\| [a-z0-9-]+-[0-9]+ \| 2026-12-(0[3-9]|1[0-5]) \|' docs/playbook/works/*/decisions.md | grep -v -e 'self-improvement-loop/' -e 'audit-2026-12-01/'   # class A: 181 rows
grep -HE '^\| [a-z0-9-]+-[0-9]+ \| 2026-12-1[1-5] \|'         docs/playbook/works/*/decisions.md | grep -v -e 'self-improvement-loop/' -e 'audit-2026-12-10/'   # class B: 53 rows
grep -HE '^\| [a-z0-9-]+-[0-9]+ \| 2026-12-1[45] \|'          docs/playbook/works/*/decisions.md | grep -v -e 'self-improvement-loop/' -e 'audit-2026-12-12/'   # class C: 24 rows
```

Every candidate row of each class was read, not matched by keyword (rows of class A dated 2026-12-03 to -10 to their first 260 to 300 characters). Class A also went through a keyword listing (`measure|baseline|benchmark|numbers`, `owner-rules|deployed block|apply|owner rule`) that found nothing more.

## The rules

| # | Rule (line of `CLAUDE.md`) | Source row, date, owner's words | Class | Recurrences |
|---|---|---|---|---|
| 1 | L7 "A work that claims an improvement measures first … do not ask" | audit-2026-12-01-9, 2026-12-02, "Sí, escribirla (Recommended)" | A | **1 clear + 2 boundary** |
| 2 | L8 "An owner rule is written in `instructions/owner-rules.md` … never by hand inside the deployed block" | audit-2026-12-01-10, 2026-12-02, "Sí, escribirla (Recommended)" | A | 0 |
| 3 | L17 "A unit that changes a rule searches the whole tree for the old wording …" | audit-2026-12-10-19, 2026-12-10, "Sí, ampliarla (Recomendado)"; widened by audit-2026-12-12-4 | B | 0 |
| 4 | L18 "In a rename or a retirement, what is new takes the new name and the old value is still read …" | audit-2026-12-10-18, 2026-12-10, "Sí, escribirla (Recomendado)"; widened by audit-2026-12-12-5 | B | 0 |
| 5 | L19 "When a wiki page states a fact that the code or the installation shows to be false … correct the page and do not ask" | audit-2026-12-10-15, 2026-12-10, "Sí, escribirla (Recomendado)" | B | 0 |
| 6 | L20 "In an audit, hide from this project a claude.ai synced skill that `/skill-doctor` reports as loaded but never used" | audit-2026-12-10-12, 2026-12-10, "Sí, escribirla (Recomendado)" | B | 0 |
| 7 | L21 "An audit keeps in a `CLAUDE.md` a line that applies only sometimes, while the file is under 200 lines" | audit-2026-12-10-13, 2026-12-10, "Sí, con el tope (Recomendado)" | B | 0 |
| 8 | L22 "An audit leaves as it is an installed copy at the user's level that is behind its source" | audit-2026-12-10-14, 2026-12-10, "Sí, escribirla (Recomendado)" | B | **0 clear + 1 boundary** |
| 9 | L23 "An audit leaves an MCP server or connector that needs authentication as it is" | audit-2026-12-10-16, 2026-12-10, "Sí, escribirla (Recomendado)" | B | 0 |
| 10 | L24 "A skill the product ships may be stricter than this repository's rules … an audit leaves it" | audit-2026-12-10-17, 2026-12-10, "Sí, escribirla (Recomendado)" | B | 0 |
| 11 | L13 "A benchmark cell runs with its repository outside the owner's home and a `HOME` of its own" | audit-2026-12-12-6, 2026-12-13, "Escribirla (Recomendado)" | C | 0 |
| 12 | L14 "Inside an accepted spec, decide a technical question yourself … `agent (delegated)`" | audit-2026-12-12-7, 2026-12-13, "Escribirla (Recomendado)" | C | 0 |
| 13 | L15 "A removal keeps a copy of what it removes before it deletes it … do not ask" | audit-2026-12-12-8, 2026-12-13, "Escribirla (Recomendado)" | C | 0 |

Rules 1 to 2 have 13 days of exposure, rules 3 to 10 have 5, rules 11 to 13 have 2.

## The recurrences

**Rule 1: 1 clear, 2 boundary.**

- trysm-ask-first-1, 2026-12-08, the owner: "Aceptar (Recomendado)". **Clear.** The row says "U1 measures trysm with playbook as installed on T7 and T8; U2, only if the criterion … is not met" and "Offered and not chosen: carrying the rule without measuring first". Source, audit-2026-12-01-9: "its first unit is a baseline or a benchmark, and later units build only what the numbers justify; do not ask". The work carries the ask-first rule, an improvement, so (c) holds.
- telemetry-3, 2026-12-13, labdrian: "Solo lo que ya se graba (Recomendado)". **Boundary.** "New recording … is built only in a later unit, and only if the baseline shows the gap"; "Offered and not chosen: adding the recording in this work from the start". It is the second half of the rule, but telemetry measures and claims no improvement, although its `spec.md` cites the rule.
- telemetry-6, 2026-12-13, labdrian: "Aceptar (Recomendado)". **Boundary.** "The later units come from the baseline … Offered and not chosen: … building the reader of the workflow log anyway". The excluded option is to build what the numbers do not justify; the scope is arguable for the same reason, and part of the row is a real change of the spec (question 4, settled in telemetry-7).

Not counted, same rule: trysm-ask-first-4, 2026-12-10, "Entregarla así (Recomendado)": after a baseline had been made, the owner declined "measuring T1 to T6 first"; telemetry-5 and trysm-announce-5, which offer no option about measuring first.

**Rule 8: 0 clear, 1 boundary.**

- audit-2026-12-12-3, 2026-12-12, "Dejarlo (Recomendado)". **Boundary.** The row leaves, at the user's level, "the deployed block of `~/.claude/CLAUDE.md` that repeats R3, R4 and R24 …, the 28 user skills the playbook instance does not load, and the line of the output style `labdrian.md:26` … that R18 qualifies"; "Offered and not chosen: trimming the repeats in `instructions/owner-rules.md`". Source, audit-2026-12-10-14: "the owner left the user-level copies that were behind … and keeps asking about a loaded text that contradicts a current rule". The deployed block and the skills are user-level copies the same audits had left (audit-2026-12-10-8, skills-approval-gate-13), but the row never says they are behind a source; the style line is the loaded text that the rule still asks about.

## Seen and not counted

| Row | Why it looked like a recurrence | Why it is not counted |
|---|---|---|
| remove-longterm-mem-22, 2026-12-10 (agent (delegated)) | Decides that `openspec/decisions/` is history, a question about what the tree search of rule 3 leaves out | Dated on the day of rule 3, and not an owner's answer |
| audit-2026-12-12-4, -5 | Widen the lines of rules 3 and 4 after trysm-cleanup U11, U14 (units, not rows) had to leave paths out one by one | Amendments written by the same pass of `audit-learning`; the evidence of rule 3 coming back sits in a spec table, outside `decisions.md` |
| audit-2026-12-13-1, 2026-12-13, "labdrian-ai (Recomendado)" | A wiki page and a fact of `LICENSE` (rule 5) | It replaces a recorded decision (audit-2026-11-25-2), which rule 5 still asks about (R8) |
| audit-2026-12-13-4, "Dejarlas (Recomendado)" | Hidden skills (rule 6) | It asks whether to leave two already hidden skills, not whether to hide a loaded one |
| audit-2026-12-13-7, 2026-12-13, "Dejarlo (Recomendado)" | A user-level `autoMode` block left as it is (rule 8) | The row names no source that the block is behind and no rule it contradicts; (c) fails |
| audit-2026-12-13-6, "Dejarlo (Recomendado)" | An MCP server left as it is (rule 9) | The finding is about the instructions of `claude-artifacts` against R18, not about authentication |

A gap that no rule covers: audit-2026-11-25-10 and audit-2026-12-12-3 are the same question (leave the user-level text that repeats the playbook's R2 to R4, R24), answered "keep" both times, and no line of `CLAUDE.md` delegates it; rule 8 covers only a copy that is behind its source. It is a subject for a later unit, not a count.

## Second reader

The owner chose rules 1 and 8 (2026-12-15). Each was recounted by a separate agent that had the rule, its source row, the definition above without the clear/boundary split, and the candidate command, and that did not see this file.

| | Mine, first pass | Reader, first pass | After the criterion |
|---|---|---|---|
| Rule 1 | 2 (trysm-ask-first-1, telemetry-3) | 3 (those two and telemetry-6), "1 if only works that claim an improvement" | clear 1, boundary 2, both sides |
| Rule 8 | 0 | 1 (audit-2026-12-12-3), noting it is mixed | clear 0, boundary 1, both sides |

The first passes did not agree: both differences were boundary rows. The criterion was then written (self-improvement-loop-6) and each reader reclassified the rows it had found, without a new search, and gave the same totals as the table above. Two limits: the criterion was written after both counts were seen, and the readers reclassified their own findings, so what the second round shows is that the clear and boundary rows are the same ones, not that a third reader would draw the same line.

## Left out of the rules

- audit-2026-12-01-11 (a test, `engine/wiki_modules_test.go`) and audit-2026-12-12-9 (no skill for retiring a component) are `audit-learning` rows, but neither is a line of `CLAUDE.md` or a file of `.claude/rules/`.
- The other lines of `CLAUDE.md` (L3 to L6, L9 to L12, L16, L25 to L27) were written by a unit or by the close of a work, and the rows and commit messages that wrote them do not name `audit-learning`.

## How far 0 reaches

- Eleven of the 13 rules are 5 days old or less, and the three newest have seen 24 later rows. A 0 says no recurrence yet, not that the rule works.
- Only rows that record a decision are read. A rule that is obeyed leaves no row, so it looks the same as a rule that no one needed; the count shows the question coming back, not the rule being followed.
- What the owner corrects in a session without a row is not seen. The baseline reads `decisions.md`, as the spec says (self-improvement-loop-2).
- The same-day rows of other works (14 on 2026-12-02, 37 on 2026-12-10, 23 on 2026-12-13) were read for the near misses above and not counted.
