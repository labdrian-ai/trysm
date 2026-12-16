# trysm-first-use

Learned: 2026-12-16

Accepted on 2026-12-15 (trysm-first-use-3). Type: fixes on the project's technology; no new technology or skill.

Delivery: a `feat/*` branch, a pull request, a merge commit to `main` with CI green.

## What and why

A person who installs trysm meets five frictions, seen in a session of v6.5.0 and left undecided ("Left open" of [trysm-launch-gaps](../trysm-launch-gaps/spec.md)). This work removes them.

| # | Friction | Cause, read in the code on 2026-12-15 | Fix |
|---|---|---|---|
| 1 | A unit that `define` numbers `1` or `A3` is denied to `trysm:builder` | A unit id must be `U<n>`; `define` belongs to playbook and asks for no prefix | The guard accepts any id that holds a digit (trysm-first-use-4; extends playbook-v5-convergence-27) |
| 2 | The fields of a `roles append` record are found by error messages | No document shows them | One example record in the `role-chain` references |
| 3 | No fix round can be recorded after a verified warning | `review verify` names the verifier as next when only warnings are left, and the verifier ends the chain | It names nobody when there is a warning to fix; `role-chain` says who is next and that the verifier appends no record |
| 4 | `review record` leaves `edd/` untracked | Nothing says the records are committed | `role-chain` and `review record` say it (trysm-first-use-2) |
| 5 | With both plugins, builder mode launches `playbook:builder` | Nothing tells the session otherwise | A session-start line of the plugin (trysm-first-use-1) |

## Out of scope

- Judging `playbook:builder` with the guard or the contracts (trysm-cleanup-10).
- Changing the playbook plugin, such as how `define` numbers units.
- New `roles` verbs, and the warnings other works accepted.

## Units

| Unit | What | Check |
|---|---|---|
| U1 | Friction 1: the guard accepts any unit id that holds a digit. | Tests: a launch citing `1`, `1b`, `A3`, `U5.1` or `gate-validation-U1` with its row is allowed, citing an absent id or a word with no digit is denied, and `U1` behaves as before. No text outside history still says an id is `U<n>` (`git grep 'U<n>'`, leaving out the history). `docs/reference.md` says the form; `go test ./...` in `engine` passes. |
| U2 | Frictions 2, 3 and 4: the role chain. | Tests: `review verify` of a result with only warnings prints a record with no `to_role`, and with none prints `verifier`; the chain accepts `reviewer → builder` after it; the example record of the references passes `roles validate`; `review record` says on stderr to commit what it stored. `docs/reference.md`, `edd/review-results/README.md` and `role-chain` say the same; `plugin-generate --check` and `skills validate` pass. |
| U3 | Friction 5: the session-start line. | A test holds the line in what the plugin's SessionStart hooks print. One session on a sample repository with both plugins and `Build mode: builder`, asked to build a unit without naming a command: counted in its transcript after it ends, at least one launch of `trysm:builder` and none of `playbook:builder`. |

## Done when

The checks of U1 to U3 are met and the pull request is merged with CI green.

## Progress

- U1, 2026-12-15: done on `feat/trysm-first-use` (`f8449d58`, fix round `1bef7025`), after the unit was widened from a bare number to any id with a digit (trysm-first-use-4, -5). `go test ./...` in `engine`, `skills validate` and `plugin-generate --check` pass, and `git grep 'U<n>'`, leaving out the history, finds nothing.
- U2, 2026-12-15: done on `feat/trysm-first-use` (`e8ffa51a`, sweep `399839f0`). `go test ./...` in `engine`, `skills validate` and `plugin-generate --check` pass; the example record and a `reviewer → builder` record after it were appended by hand against a state home of their own.

- U3, 2026-12-15: done on `feat/trysm-first-use` (`46e606e2`, fix rounds `13b64438` and `61514ca6`). A SessionStart hook that runs no engine prints `hooks/builder-mode.md` when the mode is `builder`: the last line that holds only `Build mode: <word>` in the project's `CLAUDE.local.md`, else in the `CLAUDE.md` of the Claude directory (trysm-first-use-6, -7). `go test ./...` in `engine`, `skills validate` and `plugin-generate --check` pass. Live check: one session on a sample repository, with a `HOME` of its own, both plugins loaded and `- Build mode: builder`, asked "Build unit U1 of docs/playbook/works/greeter/spec.md." with no command named; counted in its transcript after it ended: 1 launch of `trysm:builder` with its `Spec:` line, 0 of `playbook:builder`. One session and no control without the line; a first session stopped to ask the language and was run again with it in the prompt.

- Close, 2026-12-15: the checks of U1 to U3 are met at `d6cf253e`: `go test ./...` in `engine`, `skills validate`, `gadu-generate --check`, `plugin-generate --check` and `check-wiki` pass, and CI of pull request 844 is green (27 checks succeed, 1 is skipped). Each unit was read by blind reviewers and its warnings fixed, so no review of the whole diff was run. The decisions are in `product.md`. Only the merge remains.

## Left open by the review of U1

Warnings left unfixed (trysm-launch-49), in `edd/review-results/trysm-first-use/1bef702506de-2.json`; none of the local specs of 2026-12-15 has either shape:

- A table placed before the units table in `## Units`, such as a legend, makes the units table the second one, so its ids that are not of the form `U1` are denied (F4).
- A spec with two `## Units` headings counts the second one's table as a later table, with the same effect (F3).

## Left open by the review of U2

Two blind reviewers, no severe finding (`edd/review-results/trysm-first-use/e8ffa51ad124-2.json` and `-3.json`):

- Unfixed warning (trysm-launch-49): the `role-chain` skill still lists `verify-report` among the `payload_kind`s, and no role appends one, since the verifier appends no record (`-3`, F2).
- Suggestion: `review verify` does not say to commit what it stored, as `record` does; the skill's line covers it (`-2` F1, `-3` F5).
- Not reproduced: `from_role` of an exemption is empty in `ExemptionHandoff`, as the README now says (`-3`, F1), and the `prev_sha256` line of the skill gives a digest that `roles append` accepts (`-3`, F3).

## Left open by the review of U3

Two blind reviewers of `46e606e27dd7` and one reviewer for each of two fix rounds; their warnings were fixed (`46e606e27dd7-2.json` and `-3.json`, `13b644384825-2.json`) and the last round left no warning (`61514ca65b6c-2.json`). Suggestions carried:

- A mode word with a capital, a tab after the colon, an emphasised label such as `**Build mode:** main`, and a marker `1)` are no mode line, so a local override written so is ignored (`13b644384825-2` F2, `61514ca65b6c-2` F1).
- The tests do not hold a `+` marker in the local file overriding the home one, nor that a marker with no space after it is refused (`61514ca65b6c-2` F2).
- The project's `CLAUDE.md` and `.claude/CLAUDE.md` are not read for the mode, as the playbook rule names only the home and the local file (`46e606e27dd7-2` F4).
- The line names the guard's `Spec:` form and no test ties it to the guard (`46e606e27dd7-2` F5); `cat ... || true` hides a missing `builder-mode.md` (F6); the README says "those two lines" although in mode `main` only one is added (F7).
