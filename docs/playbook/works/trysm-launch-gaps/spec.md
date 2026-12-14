# trysm-launch-gaps

Learned: 2026-12-13

Close what a stranger meets in trysm before it is announced: a check of the real cycle on today's release, a real run of the shipped builder, a command that the reference still names wrongly, and the two repository files a public repository lacks (trysm-launch-gaps-1). trysm is public since the work `trysm-launch` closed on 2026-12-10 (v6.4.0 on 2026-12-13, CI and Acceptance green); what that work did not run or write is here. Type: feature on the project's technology.

Delivery: a `feat/*` branch, a pull request, a merge commit to `main` with CI green (audit-2026-11-25-3), one per unit that changes files.

No new technology and no new skill: the script `.github/scripts/acceptance.sh` and the files GitHub reads.

## Why

Read on 2026-12-13:

- `acceptance.sh --cycle` last passed on 2026-12-08, on a 4.x release; the newest is v6.4.0. The check without `--cycle` passes on each release; the cycle needs a terminal and a login, so CI never runs it.
- `--cycle` writes `Build mode: main` into the sample, so `trysm:builder` has never run in a session of the published plugin. The review at the close of `trysm-launch` left open that the shipped builder is told to follow `test-first`, has no tool to load a skill and does not know where its file is in a plugin install (trysm-launch spec, "Left open by the review at the close").
- `docs/reference.md` lines 769, 789 and 926 say "there is no `overlay manifest` wrapper" (and `registry`, `projection`); the command is `trysm`. No line of `docs/development.md` holds it any more.
- The repository has no `SECURITY.md`, its private vulnerability reporting is off (`gh api repos/labdrian-ai/trysm/private-vulnerability-reporting` gives `enabled: false`), and its only issue template is `feature.yml`, about an approved slice of delivery.

## Out of scope

- The announcement: it is defined in its own work once this one closes (trysm-launch-gaps-1).
- `CONTRIBUTING.md`, a code of conduct and a policy on pull requests from outside.
- The move to `kadiacompany` (trysm-launch-8); the install in three commands and its dependency on `andresfrei/playbook`; macOS (trysm-launch-45).
- The local `origin` URL, the pull request #815 (`feat/procedural-memory`) and the issue #293.
- What `trysm-launch` left open and no run here shows to break the cycle, such as the paths in `.atl/skill-registry.md`.

## Units

| Unit | What | Check |
|---|---|---|
| U1 | The three `overlay <wrapper>` lines of `docs/reference.md` say `trysm`. `SECURITY.md` sends who finds a vulnerability to GitHub's private report, and the setting is turned on, on the owner's yes when the unit reaches it (trysm-launch-gaps-2). `.github/ISSUE_TEMPLATE/bug.yml` asks for a version of trysm, what was done, what was expected and what happened, and its keys follow GitHub's issue-forms syntax read that day. | A search of the whole tree, leaving out the history folders of `CLAUDE.md`, finds no `overlay manifest`, `overlay registry` or `overlay projection`; `go test ./...` in `engine` passes (the docs tests that pin the reference); `gh api repos/labdrian-ai/trysm/private-vulnerability-reporting` gives `enabled: true`; after the merge the repository's GraphQL field `isSecurityPolicyEnabled` is true and `/issues/new/choose` offers the bug form, read by the owner. |
| U2 | The owner runs `.github/scripts/acceptance.sh --cycle` at a terminal, on the newest release. It opens a session on his login, which the script logs out afterwards. | The script exits 0 and prints `ok: define, build and close on the sample repository`; Progress names the release it ran on. A failure is written in Progress, with what failed, and fixed in a unit of its own. |
| U3 | A variant of `--cycle` that writes `Build mode: builder` into the sample and has the session build the change with `/trysm:role-chain`, in the same clean home and with the same login and logout (trysm-launch-gaps-3). | On the newest release, the transcript of the session holds at least one call of the agent `trysm:builder`, each of its returns holds the words RED and GREEN, and the commit of the change holds a `Risk:` trailer; the script exits 0. If the builder does not follow `test-first`, what the run shows is fixed in a unit of its own. |
| U4 | Fix of U3, added after run 2: the uninstall check of `acceptance.sh` leaves out `$XDG_STATE_HOME/trysm`, and the README and `docs/development.md` say that an uninstall leaves it (trysm-launch-gaps-6). | `--cycle-builder` exits 0 on the newest release, or the owner accepts a replay of the failed check. Done, on the replay (trysm-launch-gaps-7). |

A fix unit is added only when U2 or U3 fails, with the two-fix-round cap, and it does not lift the cap.

## Done when

`SECURITY.md`, `bug.yml` and the corrected reference are on `main` with the setting on; `--cycle` and its builder variant pass on the newest release, or each failure is fixed, or the owner accepted it as a recorded decision; the wiki check passes. Then the announcement is defined in its own work.

## Progress

- U1, 2026-12-14, built on `feat/trysm-launch-gaps-u1` (commits `docs(reference)` and `docs: add SECURITY.md`): the three lines say `trysm`, and `TestNoDocumentWritesTheCommandAsOverlay` now also fails on `` `overlay manifest` ``, `` `overlay registry` `` and `` `overlay projection` `` inside a code span (checked: it reports 3 hits on the old text); the prose uses "the overlay registry" and "the overlay manifest" are nouns and stay. `go test ./...` in `engine` passes. The private reporting was turned on after the owner's yes: `gh api repos/labdrian-ai/trysm/private-vulnerability-reporting` gives `enabled: true`. Merged on 2026-12-14 as pull request #838 (`aa64ef3d`, CI green): `isSecurityPolicyEnabled` is true and `.github/ISSUE_TEMPLATE/` holds `bug.yml`. Left for the owner: read `/issues/new/choose` and confirm it offers the bug form.
- U3 script, 2026-12-14, built on `feat/trysm-launch-gaps-u3` (commit `59f54118`): `acceptance.sh --cycle-builder` writes `Build mode: builder` into the sample, tells the owner to build with `/trysm:role-chain`, and then counts the subagent runs whose `agentType` is `trysm:builder` (at least one, each last message holding the words RED and GREEN) and the commits of `greet.sh` after the sample's first (at least one, each with a `Risk:` trailer); it needs `jq`. Checked: `bash -n`, shellcheck, `go test ./...` in `engine`, and the count function against six fixtures (one good, five bad: no GREEN, no RED, another agent type, no Risk trailer, no commit), which is not a session. The format it reads (`<config>/projects/*/*/subagents/agent-*.meta.json` and `.jsonl`) was read on transcripts of this repository, not on one of the published plugin. Not done: the real run on the newest release, which is the check of U3 and the owner's.
- U2, 2026-12-14, on v6.5.0 (the newest): `acceptance.sh --cycle` exited 0 and printed `ok: define, build and close on the sample repository`, then `acceptance passed on Linux x86_64` (the install of 6.4.0, the update to 6.5.0, the rollback and the uninstall passed too). The first run failed before the session with `claude does not run with an empty home`: `claude` on the owner's PATH is the wrapper `~/bin/claude`, so the run needed `CLAUDE_BIN=~/.local/bin/claude`, which the script names; it is the owner's setup, not a defect of the script. In the session, `define` offered a clean session and the owner took it, where the script's step 3 says no; the build and `close` still ran and finished, and `close` committed the work in the sample.
- U3 run 1, 2026-12-14, on v6.5.0: the run of the script never ended: after the session it was still waiting at its last question when the check was read off the data the session had left. That check, replayed by hand, failed with `a return of trysm:builder holds no RED`, which was a defect of the check and not of the product: it read the last text message of the subagent, and `trysm:builder` returns through its `SubagentHandback` call (`input.message`), so it read nothing. The session itself did what U3 asks: `/trysm:role-chain` launched `trysm:builder` twice (build of U1, commit `92335bd`; one fix round for two review warnings, commit `1e92fb1`), each return holds the test-first table with RED and GREEN, and both commits end with `Risk: none` (the fix one also with `Review-Fix: F1, F2`). Fixed in the script (commit after `2b9041c7`): the return is the last `SubagentHandback` message or else the last text, and the `Risk:` trailer is asked of the first commit that changes `greet.sh`, the commit of the change, because the session went on to build two backlog units with `playbook:builder` (not in the chain), whose commit `26806cc` has none. The corrected check, run on the data that session left (a temporary folder, deleted afterwards at the owner's word; the run of the script was then cut off, since its script file had been edited and its folder removed while it waited), exits 0 with 2 builder runs and the Risk trailer; nine fixtures (handback and text, no RED, no GREEN, other agent, no Risk on the first commit, a later commit without Risk, no commit) give the expected result. It is a replay on that data, not a new run of the script, so U3's check ("the script exits 0") is not yet met. I counted the fix as part of building U3, not as a fix round of the cap.
- U3, 2026-12-14: accepted by the owner on the replay, not on a second run (trysm-launch-gaps-5). Pull request of `feat/trysm-launch-gaps-u3` open, with the U3 script, its docs and the records of U2 and U3.
- U3 run 2, 2026-12-14, on v6.5.0: `--cycle-builder` printed `ok: define, build and close on the sample repository`, `ok: 1 run(s) of trysm:builder, each returned RED and GREEN` and `ok: the first commit of greet.sh, c0632a1…, has a Risk trailer`, which is the check of U3 met on a real run. It then failed at the uninstall check: `files left outside the Claude home: …/state/trysm`, the role-chain records that `trysm roles append` wrote (`--cycle` writes none, which is why U2 passed). The product does what it documents: the state of its commands stays after an uninstall; the check and the README were wrong about it. Fixed as U4 (decision trysm-launch-gaps-6, the first fix round of U3 by the cap). Replay on the data of that run: the `find` check fails on the function as it was, with the same message, and passes on the fixed one. Not run since: the rest of the script after that check (`session`, and the lifecycle of 6.4.0, the update, the rollback and the uninstall), which passed in U2's run of the same code and does not depend on the builder. So `--cycle-builder` has not yet exited 0 as a whole.
- U4, 2026-12-14: accepted by the owner on the replay, not on a third run (trysm-launch-gaps-7). U2, U3 and U4 are done; what is left of the work is the merge of the pull request, the owner's reading of `/issues/new/choose` (U1) and `close`.
- Merged on 2026-12-14 as pull request #839 (`83bb5508`, 28 checks green, one skipping as before): U2, U3 and U4 are on `main`.
- U1, 2026-12-14: the owner read `/issues/new/choose` and it offers the bug form.
- Close, 2026-12-14: the review of the whole diff found two faults, both fixed on `feat/trysm-launch-gaps-close`. The bug form and `SECURITY.md` asked for `trysm version`, which the plugin's command does not have (`error: unknown subcommand "version"`); they now name `claude plugin list`. The builder check of `acceptance.sh` took a closing text over the handback before it; checked with fixtures against the function before and after. Checked too: `go test ./...` in `engine`, `bash -n`, shellcheck and the wiki check.
- Release: the runs of U2 and U3 were on v6.5.0. v6.6.0, released later that day, differs from it only in `acceptance.sh`, documents and the wiki (`git diff --stat v6.5.0 v6.6.0`), so they cover the same product.

Closed on 2026-12-14. The announcement is defined in its own work.

## Left open

Seen in the session of U3 run 1 (v6.5.0), not decided; each is for the owner to take into a unit or drop:

- `/playbook:define` numbers the units of a spec `1`, `2`, and the guard of `trysm:builder` accepts only `U<n>`: the session had to rename the unit by hand before it could launch the builder.
- `trysm roles append` and `roles validate` have no documented input: the session found the fields by trial, from the error messages (about a dozen calls; the session of run 2 did the same).
- The role chain refuses a step from `verifier` to `builder`, `reviewer` or `sweeper`, so the fix round that follows a verified warning could not be recorded (in run 2, with no fix round, the verifier's own record still could not be written).
- `trysm review record` leaves `edd/` untracked and not ignored in the repository where it runs (seen in both runs).
- With both plugins and `Build mode: builder`, the main session's first launch was `playbook:builder`; only the explicit `/trysm:role-chain` led to `trysm:builder`, and the backlog units after it went to `playbook:builder` again (no `Risk:` trailer on their commit).
