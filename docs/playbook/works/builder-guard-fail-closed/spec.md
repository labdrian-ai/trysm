# builder-guard-fail-closed

Learned: 2026-12-16

Accepted on 2026-12-16 (builder-guard-fail-closed-3). Type: feature on the project's technology; no new technology and no new skill.

Delivery: a `feat/*` branch, a pull request, a merge commit to `main` with CI green (audit-2026-11-25-3).

## What and why

The plugin's builder guard denies a launch of `trysm:builder` that cites no unit of an accepted spec. Its hook ends in `|| true`, so when the engine is installed and fails, the launch goes through and nothing is shown. Seen on 2026-12-16, running the hook of `plugins/trysm/hooks/hooks.json` in a home and a repository of its own, with a `trysm:builder` launch that cites no unit: a healthy engine denied it, and an engine that exits 1 let it through with exit 0 and no output.

After this work, a launch of `trysm:builder` is denied when the engine is installed and fails to answer for it: it exits with an error, is killed, or does not answer within a time limit. The denial says that the guard could not run, so the user does not read it as a spec problem. Every other agent launches as it does today (builder-guard-fail-closed-1, -2).

The hook runs on every `Agent` call, and Claude Code's `if` cannot filter an `Agent` call by its agent ([hooks guide](https://code.claude.com/docs/en/hooks-guide), read 2026-12-16), so the decision to deny is taken in the hook's own command and not with `onFailure: "block"` (builder-guard-fail-closed-2).

## Out of scope

- A machine with no engine: the hooks of trysm go on doing nothing there, as `README.md` says (builder-guard-fail-closed-1).
- The other hooks of the plugin that end in `|| true`: the skill approval guard, the contracts of an `Agent` call, the review hooks and the projection hooks.
- The hooks that an install from a clone writes in `settings.json`.
- An engine that exits 0 and prints something that is not its reply.
- `onFailure`, `engines` in `plugin.json` and `claude plugin eval`.

## Units

| Unit | What | Check |
|---|---|---|
| U1 | Baseline: run the builder guard's hook command, as `plugins/trysm/hooks/hooks.json` holds it before any change, in a home and a repository of its own, and write `baseline.md` in this folder. No code is committed. | `baseline.md` holds the command that ran it and, for each of these 10 cases, denied or allowed and the seconds it took: a `trysm:builder` launch that cites no unit with the engine healthy, missing, exiting 1, killed by a signal and hanging; a `trysm:builder` launch that cites a valid unit with the engine healthy; an `Explore` launch with the engine healthy, missing, exiting 1 and hanging. A hang is stopped by the script and recorded as no answer. |
| U2 | The hook command that `engine plugin-generate` writes denies the launch when the engine fails, with a time limit of its own, and `docs/reference.md` says so. | A test runs the generated command over the 10 cases of U1 and passes with: denied for `trysm:builder` citing no unit with the engine healthy, exiting 1, killed and hanging (the last within the limit plus 2 seconds); allowed for `trysm:builder` citing no unit with the engine missing, for `trysm:builder` citing a valid unit, and for the four `Explore` cases (the hanging one within the limit plus 2 seconds). `plugin-generate --check` passes, `claude plugin validate` passes on the plugin, and a search of the tree outside the history folders finds no text that says the plugin's guard lets a builder through when the engine fails. |

## Done when

U1 and U2 are met.

## Progress

- U1, 2026-12-16: done. [baseline.md](baseline.md) holds the 10 cases and the script that ran them: an engine that exits 1 or is killed lets the builder through, and one that hangs holds the builder and `Explore` until the script stops it at 30 s.
- U2, 2026-12-16: done on `feat/builder-guard-fail-closed` (`d5a0c8d8`, fix round `bf28f7ee`; builder-guard-fail-closed-4). `TestThePluginsBuilderGuardHookDeniesTheBuilderWhenTheEngineFails` runs the generated command over the 10 cases of U1 and passes; `plugin-generate --check` and `claude plugin validate` pass. The hook ran with `sh -c` in the tests, not inside a Claude Code session.
- Close, 2026-12-16: the checks of U1 and U2 are met on `main` at `e1f19a1e`, merged in pull request 848 with CI green (27 checks succeed, 1 is skipped) and released as v6.9.0; the branch `stable` holds the new hook. A review of the whole diff left no finding.

## Left open by the review of U2

Two blind reviewers of `d5a0c8d8` and one of the fix round `bf28f7ee`; no severe finding. Warnings left unfixed (trysm-launch-49), in `edd/review-results/builder-guard-fail-closed/`:

- On a machine where `timeout -k` does not run, an engine that hangs is waited for with no limit, so the builder is not denied by the guard (`bf28f7eeb263-2` F1; builder-guard-fail-closed-4).
- A process that the engine starts and that outlives it holding stdout keeps the hook waiting past the limit. `roles builder-guard` starts no process today (`d5a0c8d8ad94-2` F1).

Not reproduced: `d5a0c8d8ad94-3` F1 says the docs test fails on a phrase with backticks; the test normalises them and passes. Suggestions carried: the cause named for status 124 or 137 can be the wrong one (`-3` F3), an engine file with no execute bit counts as no engine (`-2` F3), and no test runs a `timeout` that refuses `-k` (`bf28f7eeb263-2` F3).
