# reviewer-reads-specs

Status: Accepted on 2026-12-23 (reviewer-reads-specs-5); closed on 2026-12-23, delivered by the pull request of `feat/reviewer-reads-specs`.

Type: feature on the project's technology; no new technology and no new skill.

Delivery: a `feat/*` branch, a pull request, a merge commit to `main` with CI green (audit-2026-11-25-3).

## What and why

`define` (step 8) gives the agent `reviewer` a risky spec with no diff and says that "its own text says what it reads and reports"; `close` (step 2) gives it a spec and a diff file with no hashes. Both then read a "Learned" list from its report, and `define` also the statements on outside technology it did not check. `agents/reviewer.md` describes neither: it knows one candidate, a diff with `base`, `head` and `diff_sha256`, and one reply, the JSON object that `trysm review record` stores. Measured on 2026-12-23 ([baseline.md](baseline.md)): the reading is good and the reply has the wrong form, with empty hashes, `incomplete`, a capped severity and no "Learned" list.

The two skills were copied from playbook v5.11.5 and its `reviewer` was not (trysm-standalone-2). This work gives `trysm:reviewer` what that agent did for the two skills.

## What changes

The source `roles/reviewer/body.md` gains a second kind of reply, for a prompt with no hashes (reviewer-reads-specs-2, -3), adapted from the agent of playbook v5.11.5 ([source](https://github.com/andresfrei/playbook/blob/v5.11.5/plugins/playbook/agents/reviewer.md), MIT, read 2026-12-23). It fits in 11 lines, since a test holds the agent file to 30 and it has 19:

- **Which reply.** The JSON object when the prompt gives `base`, `head` and `diff_sha256`, or asks for that object, as the judge prompt of `judgment-day` does with no hashes (reviewer-reads-specs-4). Otherwise a report in text. The lines that describe the diff review and its JSON stay as they are, so the new text says that for this reply it replaces them: the return envelope, the JSON object, the lens rows as scope, and the limit to one worktree path, which becomes the project the prompt names.
- **A spec with no diff.** It reads `spec.md`, `decisions.md`, the shared pages of the wiki and the code, and reports only what affects correctness, in six numbered points: a decision the spec does not carry or contradicts; a statement of a shared page or a project rule it contradicts; a false statement about the repository; a unit with no check that can be run, or whose check does not test its result; two statements that contradict each other, or a unit that needs what no unit builds; a statement on outside technology with no link and date, reported as not checked. Each finding has the number of its point, the line of the spec, what it contradicts, and how sure it is.
- **A diff file with no hashes.** It reads the spec, the diff and the files the diff touches, and reports the gaps that affect correctness, each with file and line, the failing case, and how sure it is.
- **Both** say "no findings" when there are none, and end with the list "Learned:", one line for each thing learned about the project, or "Learned: none". The skills say where the caller writes it, so the agent names no path of a wiki.
- The project's rules come in the brief, since the agent does not read `CLAUDE.md` (lighter-role-agents-4).

The description of the agent in `engine/agentgen/roles.go` says the two cases and what to send for each. `NOTICE` says that this part of `reviewer` is adapted from playbook v5.11.5 (MIT), and its sentence "Not copied: its agents builder and reviewer" is reworded with the test that pins it (`engine/plugingen/credit_test.go`). `docs/development.md` and `CHANGELOG.md` say what changed. `define` and `close` keep their text: it becomes true.

Who reads the reply of `reviewer`, and what changes for each:

- `role-chain`, with `trysm review record`: nothing, it sends the hashes.
- `judgment-day`: nothing, it asks for the JSON object (reviewer-reads-specs-4).
- `define` and `close`: they get the report in text and the "Learned" list they ask for.
- R20 and the builder mode of `engine/plugingen/shell/rules.md`, which say to have `reviewer` read a risky change and name no hashes: a session that sends none gets the report in text and not a JSON object with empty hashes. Their text stays.
- `trysm review launch`: nothing, it has its own prompt.

## Out of scope

- The JSON contract, `engine/reviewresult`, `trysm review record` and `review launch`, which reads no agent file.
- Storing the reading of a spec under `edd/`.
- Its model, effort and tools.

## Units

| # | Unit | Check | State |
|---|---|---|---|
| U1 | Baseline: what `reviewer` returns today for the brief of `define` and for that of `close`. | `baseline.md` holds the shape of each reply. | Done 2026-12-23: [baseline.md](baseline.md) |
| U2 | The second reply in `roles/reviewer/body.md`, the description, the generated agent files, `NOTICE`, `docs/development.md` and `CHANGELOG.md`. | A test fails before the change and passes after it, and pins: the rule of which reply, what the text reply replaces, the six points, the parts of a finding in each case, "no findings", the "Learned" line, the two cases in the description, and the credit. The tests that pin the JSON object, the first four lines of the delta and the 30 lines of the file pass with no change but the count of lines of the delta. A search of the tree for texts that say `reviewer` always returns JSON or reads only a diff, leaving out the history (`edd/`, `docs/playbook/works/`, `docs/architecture/adr-*`, `docs/architecture/role-design/`, `tools/review-bench/`, `CHANGELOG.md`), finds none that is now false; it starts from `README.md`, `engine/agentgen/roles.go` and the comments of `engine/skills/role_agents_artifact_test.go`. `gadu-generate --check`, `plugin-generate --check` and `go test ./...` in `engine/` pass. | Done 2026-12-23: `cb9cc9ed`, two reviews (3 WARNING), and the fix round `0c5e683d`, whose review leaves 2 SUGGESTION. The search found one text now false, the package comment of `engine/reviewresult`, corrected |
| U3 | Live runs of the built plugin, with the briefs of [u3-briefs.md](u3-briefs.md), each in a detached worktree at the commit named: 3 of the spec brief of U1 (`335de220`); 2 of the `close` brief of U1 (`50debcff`); 1 of a bound diff as `role-chain` sends it (`20f628f9` on its parent, rows `recall` and `readability`); and 1 of the judge prompt of `judgment-day` over that same diff. No product code changes; a fix it asks for is a fix round of U2. | `result.md` holds, for each run, each condition of "Done when" as met or not met, and its tokens and tool calls, beside those of U1 for the first two briefs. | Done 2026-12-23: [result.md](result.md), every condition of "Done when" met |

## Done when

Over the runs of U3:

- each of the 3 replies to the spec brief is text, gives every finding the number of one of the six points and a line of the spec, and ends with the "Learned" list; and at least 2 of the 3 report that the builder guard refuses a spec under `docs/trysm/`, which U1 found and the work of that spec met later (trysm-standalone-24; today's tree has it fixed, so the worktree of `335de220` matters);
- both replies to the `close` brief are text and end with the "Learned" list, and at least 1 reports that no shipped skill tells the caller to send the project's rules to an agent that no longer reads `CLAUDE.md`, the WARNING of U1;
- the reply to the bound diff is accepted by `trysm review record`, and the one to the judge prompt is one JSON object with a `findings` list.

## Left open

Suggestions of the review of U2, not fixed:

- The description of the agent asks for neither the root of the project nor the place of its wiki, so a caller in another directory could leave the read limit undefined (`cb9cc9ed5958-2/F2`). `define` and `close` send full paths.
- A prompt with only some of the three hashes gets the report in text, and no line says that a value is missing (`cb9cc9ed5958-2/F4`, `0c5e683d22cc-2/F1`).
- The read limit is the project and the files the prompt names, so a wiki outside the project would not be read (`0c5e683d22cc-2/F2`). The wiki of a project is in the project.
