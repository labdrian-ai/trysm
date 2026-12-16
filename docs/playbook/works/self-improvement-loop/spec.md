# self-improvement-loop

Learned: 2026-12-16

Accepted on 2026-12-15 (self-improvement-loop-4). Type: feature on the project's technology; no new technology and no new skill.

Delivery: a `feat/*` branch, a pull request, a merge commit to `main` with CI green (audit-2026-11-25-3).

## What and why

The owner asked whether the way the agents write, review and fix is recursive self-improvement, and chose to define a work on it (self-improvement-loop-1). Today the loop is open and has an owner in the middle:

| Step | Who does it today |
|---|---|
| Measure review yield and fix rounds | `telemetry reviews` and `telemetry report`. |
| Find what repeats across works | `audit-learning`, a skill of the playbook plugin by andresfrei, on the owner's request; it keeps no record of its own (cross-work-learning-3). |
| Accept a delegation or a rule | The owner, in a `decisions.md` row and a line of the project's `CLAUDE.md` (R6, R18). |
| Check that the rule worked | Nobody. |

This work closes the last step: after a rule enters, count whether the same question or correction comes back in a later work (self-improvement-loop-2). No agent accepts a rule or rewrites its own rules or tools; the owner stays the gate (R18), unless the owner delegates a class of rules in the project's `CLAUDE.md` (R6). Later units build only what the numbers of U1 justify (the rule of this repository's `CLAUDE.md`).

## Definitions (Proposed, accepted with the spec)

- A rule of the loop: a line of the project's `CLAUDE.md` or a file of `.claude/rules/` that a `decisions.md` row, written by a pass of `audit-learning`, names as its source. Its date is the date of that row.
- A recurrence: a `decisions.md` row of another work, dated after the rule, that gives the same answer to the same question, or the same correction, that the rule covers. The test is the one of `audit-learning` (the same thing in two works, cross-work-learning-5), settled by quoting both rows.

## Out of scope

- Changing `audit-learning` or any file of the playbook plugin. A proposal to its author may be drafted as text by a later unit, and sending it is the owner's decision when it arrives (self-improvement-loop-3; R14, R24).
- An agent that accepts rules, or rewrites its own rules or tools.
- New recording of any kind (telemetry-3): the baseline reads `decisions.md`, `CLAUDE.md`, `.claude/rules/` and git.
- Review findings per unit and the ask-first benchmark as measures of a rule (offered and not chosen, self-improvement-loop-2).

## Units

| Unit | What | Check |
|---|---|---|
| U1 | Baseline: for each rule of the loop that exists on the day of the unit, count its recurrences with a throwaway script or by reading, and write `baseline.md` in this folder. No code is committed. | `baseline.md` holds, for each rule, its source row and date, the count of recurrences dated after that date with the IDs of both rows and their quotes, and the command that listed the candidates; a rule with none says 0. It gives the number of rules and the number with at least one recurrence, counted on the day it is written. A second reader recounts two rules chosen by the owner and gets the same counts; the wiki check passes. |
| U2 | The owner reads `baseline.md` and decides what comes next: a unit that closes the gap in this repository (a report of `telemetry`, a hook, a skill), a proposal to the playbook's author drafted as text, or stopping. | The decision is recorded in `decisions.md` with the owner's words; units are added to this spec only then. |

| U3 | A reader in `telemetry/`: `telemetry loop [--repo DIR] [--skip-work NAME] [--ids] [--json]` lists the rows that a commit naming `audit-learning` added to a `decisions.md` (a row that the commit only changed is not added), each with its ID, work, date and whether its text names `CLAUDE.md` or `.claude/rules/`, and for each the count of rows of other works dated strictly after it, with their IDs under `--ids` or `--json`. It reads only the `decisions.md` files and `git log`, prints no text of a row, and decides nothing about recurrences (self-improvement-loop-8). | Counted on a worktree of commit `526ee39d` with `--skip-work self-improvement-loop`: 17 rows found, of which 15 name a rule file (not audit-2026-12-10-19 nor audit-2026-12-12-9); the rows of `audit-2026-12-01` have 181 later rows, those of `audit-2026-12-10` 53 and those of `audit-2026-12-12` 24, the numbers of the classes A, B and C of [baseline.md](baseline.md). A fixture test proves the date rule (a row of the same day is not after), the exclusion of the row's own work and of `--skip-work`, a commit that does not name `audit-learning`, and a row the commit only changed. The module's tests and the wiki check pass, and `telemetry/README.md` says what it reads. |

## Progress

- U1 done on 2026-12-15: [baseline.md](baseline.md). 13 rules of the loop; 1 has a clear recurrence (rule 1, measure first: trysm-ask-first-1) and 2 have a clear or boundary one (rule 8, a user-level copy left: audit-2026-12-12-3, boundary). The 11 others have 0: one with 13 days of exposure, seven with 5 and three with 2. The second readers of rules 1 and 8 first differed from the count in boundary rows and agreed after the clear/boundary criterion (self-improvement-loop-6). 
- U2 done on 2026-12-15: the owner chose to stop and run the same count again later (self-improvement-loop-7); the same day he asked to build instead, and U3 was added (self-improvement-loop-8, which replaces -7).
- U3 done on 2026-12-15: `telemetry loop [--repo DIR] [--skip-work NAME]... [--ids] [--json]` (`telemetry/loop.go`, `telemetry/cmd/telemetry/loop.go`; tests in `telemetry/loop_test.go` and `telemetry/cmd/telemetry/loop_test.go`, one of them on a throwaway git repository). On a worktree of `526ee39d` with `--skip-work self-improvement-loop` it lists 17 rows, 15 of which name a rule file, with 181 later rows for the three of `audit-2026-12-01`, 53 for the eight of `audit-2026-12-10` and 24 for the six of `audit-2026-12-12`: the classes A, B and C of the baseline. It lists 17 rows for 13 rules: the others are two amendments (audit-2026-12-12-4, -5), a test (audit-2026-12-01-11) and a decision to write no skill (audit-2026-12-12-9), which a person leaves out. `telemetry/README.md` and `telemetry/cmd/telemetry/README.md` say what it reads.

## Left open

- The recount: `telemetry loop` lists the rows and their candidates, and a person reads the candidates as in [baseline.md](baseline.md); it runs again in a later work, when the rules have more exposure, and no date is set (self-improvement-loop-8). The reading was most of the cost of U1 and the reader does not cut it.
- A question with no rule: audit-2026-11-25-10 and audit-2026-12-12-3 asked the same thing (leave the user-level text that repeats the playbook's R2 to R4 and R24) and got the same answer; no line of `CLAUDE.md` delegates it, and the owner did not choose to write one.
- Not built: a reader that judges recurrences, and a proposal to the author of `audit-learning`; the baseline did not justify either (self-improvement-loop-3, -8).
- Delivery: the branch `feat/self-improvement-loop` (renamed from `docs/self-improvement-loop-define` on 2026-12-15, since it carries code) held the definition, U1 and U3; it was merged in pull request 846 (merge commit `3520a35f`, 2026-12-15) and deleted.

## Done when

U1 is met and the owner's decision of U2 is recorded. Units added after it carry their own checks.
