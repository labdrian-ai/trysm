# reviewer-reads-specs

Status: Draft, opened on 2026-12-23 (reviewer-reads-specs-1), waiting for the owner's acceptance.

Type: feature on the project's technology; no new technology and no new skill.

Delivery: a `feat/*` branch, a pull request, a merge commit to `main` with CI green (audit-2026-11-25-3).

## What and why

`define` (step 8) gives the agent `reviewer` a risky spec with no diff and says that "its own text says what it reads and reports"; `close` (step 2) gives it a spec and a diff file with no hashes. Both then read a "Learned" list from its report, and `define` also the statements on outside technology it did not check. `agents/reviewer.md` describes neither: it knows one candidate, a diff with `base`, `head` and `diff_sha256`, and one reply, the JSON object that `trysm review record` stores. Measured on 2026-12-23 ([baseline.md](baseline.md)): the reading is good and the reply has the wrong form, with empty hashes, `incomplete`, a capped severity and no "Learned" list.

The two skills were copied from playbook v5.11.5 and its `reviewer` was not (trysm-standalone-2). This work gives `trysm:reviewer` what that agent did for the two skills.

## What changes

The source `roles/reviewer/body.md` gains a second kind of reply, for a prompt with no hashes (reviewer-reads-specs-2, -3):

- **Which reply.** The JSON object when the prompt gives `base`, `head` and `diff_sha256`, or asks for that object, as the judge prompt of `judgment-day` does with no hashes (reviewer-reads-specs-4). Otherwise a report in text. The lines that describe the diff review and its JSON stay as they are.
- **A spec with no diff.** It reads `spec.md`, `decisions.md`, the shared pages of the wiki and the code, and reports only what affects correctness, in the six points of the agent of playbook v5.11.5: a decision the spec does not carry or contradicts; a statement of a shared page or a project rule it contradicts; a false statement about the repository; a unit with no check that can be run, or whose check does not test its result; two statements that contradict each other, or a unit that needs what no unit builds; a statement on outside technology with no link and date, reported as not checked. Each finding has the line of the spec, what it contradicts, and how sure it is.
- **A diff file with no hashes.** It reads the spec, the diff and the files the diff touches, and reports the gaps that affect correctness, each with file and line, the failing case, and how sure it is.
- **Both** say "no findings" when there are none, and end with the list "Learned:", one line for each thing learned about the project, or "Learned: none". The skills say where the caller writes it, so the agent names no path of a wiki.
- The project's rules come in the brief, since the agent does not read `CLAUDE.md` (lighter-role-agents-4).

The description of the agent in `engine/agentgen/roles.go` says the two cases and what to send for each. `NOTICE` says that this part of `reviewer` is adapted from playbook v5.11.5 (MIT). `docs/development.md` and `CHANGELOG.md` say what changed. `define` and `close` keep their text: it becomes true.

## Out of scope

- The JSON contract, `engine/reviewresult`, `trysm review record` and `review launch`, which reads no agent file.
- Storing the reading of a spec under `edd/`.
- Its model, effort and tools.

## Units

| # | Unit | Check | State |
|---|---|---|---|
| U1 | Baseline: what `reviewer` returns today for the brief of `define` and for that of `close`. | `baseline.md` holds the shape of each reply. | Done 2026-12-23: [baseline.md](baseline.md) |
| U2 | The second reply in `roles/reviewer/body.md`, the description, the generated agent files, `NOTICE`, `docs/development.md` and `CHANGELOG.md`. | A test that pins the rule of which reply, the six points and the "Learned" line fails before the change and passes after it; the tests that pin the JSON object and the first four lines of the delta pass unchanged, but for the count of lines; `gadu-generate --check`, `plugin-generate --check` and `go test ./...` in `engine/` pass. | Open |
| U3 | Live runs of the built plugin with the inputs of U1: 3 of the spec brief, 1 of the `close` brief, 1 of a bound diff as `role-chain` sends it, and 1 of the judge prompt of `judgment-day`. No product code changes; a fix it asks for is a fix round of U2. | `result.md` holds, for each run, whether "Done when" is met, with the tokens and tool calls beside those of U1. | Open |

## Done when

Over the runs of U3:

- each of the 3 replies to the spec brief is text, places every finding in one of the six points with its line of the spec, and ends with "Learned:"; and at least 2 of the 3 report that the builder guard refuses a spec under `docs/trysm/`, which U1 found and the work of that spec met later (trysm-standalone-24);
- the reply to the `close` brief is text, ends with "Learned:", and reports the finding of U1;
- the reply to the bound diff is accepted by `trysm review record`, and the one to the judge prompt is one JSON object with a `findings` list.
