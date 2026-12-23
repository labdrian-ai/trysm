# reviewer-reads-specs

Status: Draft, opened on 2026-12-23 (reviewer-reads-specs-1). Not accepted: the skill `define` starts at its step 4, on the branch `feat/reviewer-reads-specs`.

Delivery: a `feat/*` branch, a pull request, a merge commit to `main` with CI green (audit-2026-11-25-3).

## The problem

- `skills/define/references/steps.md`, step 8, gives the agent `reviewer` a risky spec with no diff, says that "its own text says what it reads and reports", and then reads from its report a "Learned" list and the statements about outside technology it did not check.
- `agents/reviewer.md` describes only a diff: the candidate is `base`, `head` and `diff_sha256`, the scope is the lens rows of the prompt, and the whole reply is one JSON object. It has no spec reading, no "Learned" list and no place for a statement not checked.
- `skills/close/references/steps.md`, step 2, also reads a "Learned" list from the report of `reviewer`, and gives it a diff file with no hashes and no lens rows.

Found by the two reviews of lighter-role-agents U3 (`20f628f98cd6-2` F3, `20f628f98cd6-3` F4).

## Known before the interview

- The first unit measures: what `reviewer` returns today when it is launched as `define` step 8 says.
- `trysm review record` holds the JSON contract of the reply to a diff, so a change to it touches `engine/review`.
- The agent files are generated from `roles/` by `gadu-generate`.

## Open

- Where the reading of a spec lives: a second mode in the agent `reviewer`, a brief that `define` carries, or an agent of its own.
- Whether `close` keeps the "Learned" list, and in what form.
