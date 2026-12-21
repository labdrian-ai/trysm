# telemetry

Read-only reports over what the agent workflow records: the cost and efficiency of Claude Code session logs, the yield of the reviews stored in `edd/review-results/` with the fix rounds that follow them, and the decision rows that an `audit-learning` pass wrote, with the rows of other works that came after each.
Standard library only; imports nothing else from this repository.
Design record: `docs/architecture/adr-telemetry-cost-baseline.md`. Ledger: `odd/tasks/telemetry-cost-baseline.md`, at the tag `archive/pre-cleanup-history`.

```bash
cd telemetry
go run ./cmd/telemetry report                 # human tables, default roots
go run ./cmd/telemetry report --json          # the same data as stable JSON
go run ./cmd/telemetry report --prices prices.json --top 5
go run ./cmd/telemetry reviews --repo ..      # review yield and fix rounds of a repository
go run ./cmd/telemetry reviews --repo .. --json
go run ./cmd/telemetry loop --repo .. --skip-work NAME --ids   # rows of the audit-learning rules and the rows after them
go run ./cmd/telemetry skills --claude-root DIR --project TEXT --since 2026-12-09   # the context read by each run of audit and close
go run ./cmd/telemetry launches --repo .. --since 2026-12-09   # the launches of each reviewed commit and what only the blind one found
go run ./cmd/telemetry units --repo .. --claude-root DIR --project TEXT --since 2026-12-09   # context read and questions asked for each unit closed
```

Usage details, exit codes and the price-table format: `cmd/telemetry/README.md`.

## What it measures

Per call: fresh input, cache read, cache write and output tokens, plus the recorded cost when a call carries one (Claude logs do not).
Grouped by main thread vs subagent, model, agent type, project, source, day and branch (the `gitBranch` of each log line), with context-per-call
percentiles (nearest rank), the cache-read share and the context tokens read per output token.
With `--works DIR` (the work folders, `docs/playbook/works`) the branch is joined to a work and a unit: a branch names a work when what follows its first slash is the folder name or starts with it and a dash (`docs/telemetry-define`), and a unit when only `-uN` follows (`feat/telemetry-u2`). The report adds the groups by work and by unit, and the share of context read on a branch that names a work and on one that names a unit; a branch of a work that has no folder is in `(none)`. The sessions that define or close a work run on `main` or `docs/*` and have no unit. `--project TEXT` keeps only the projects whose folder name holds TEXT, so the share is that of one repository.

`reviews` reads two things (work `telemetry`, units U2 and U3):

- `<repo>/edd/review-results/<feature>/`: the results (`<head12>-<n>.json`) give findings by severity, evidence class (`deterministic`, `inferential`) and cause (`introduced`, `worsened`, `behavior-activated`, `pre-existing`, `unknown`); the verifier replies (`*.verifier.json`) give its verdicts (`reproduced`, `not-reproduced`, `not-run`). Sweeps, exemptions, sweeper and polisher records are counted as other files and not read. A value outside those sets is counted as `other`.
- The git history of the repository, with two read-only `git log` queries: the month of a result is the month of the first commit that added it under `edd/review-results/` or the legacy `odd/review-results/`, and the commits with a `Review-Fix:` line give the fix rounds. A commit is in round 1 when the results it names reviewed no fix commit, and in round 1 + the highest round of the fix commits it names otherwise; a round above 2 is over the cap of `skills/role-chain/references/rounds.md`. No commit carries the trailer before 2026-12-05, so earlier rounds are not counted.

Counts are grouped by feature (the folder name), by month, and for the fix commits by round and feature. A result does not name the unit it reviewed, so there is no count by unit.

`loop` reads two things (work `self-improvement-loop`, unit U3):

- The git history of the repository, with one read-only `git log -p` over the commits whose message names `audit-learning`, restricted to `docs/playbook/works/*/decisions.md`: the rows those commits add, each with its ID, work, date and whether its text names `CLAUDE.md` or `.claude/rules/`. A row that a commit only changes is not an added one.
- The `decisions.md` files of the working tree: for each row above, the rows of other works dated strictly after it (a row of the same day is not after), counted and, with `--ids` or `--json`, listed. `--skip-work NAME` leaves a work out as a holder of rows and as a source of later rows.

It decides nothing: whether a later row is a recurrence of the rule, and whether a row names a rule of the loop at all, is read by a person (`docs/playbook/works/self-improvement-loop/baseline.md` says how it was counted).

`units` reads three things (work `trysm-productivity`, unit U1):

- The git history of the repository, with one read-only `git log -p` from HEAD over `docs/playbook/works/*/spec.md`: a unit is *closed* by the first commit that adds a line writing it as done, either a row of the units table whose state cell starts with `Done`, `Built` or `Closed`, or a progress bullet that opens with the unit and the word (`- U2, 2026-12-15: done on ...`, `- U10, U11 and U14 done on ...`). The commit time is the committer's. The first commit that touched a spec is the start of its work. A unit that the spec wrote in some other way is not closed for the report, and a unit that only a branch outside HEAD closed is not in it.
- The window of a unit is the time from the previous closing commit of the work (or the start of the work) to its own, `(start, end]`; units closed by one commit share one window and one row. The log lines come from every `--claude-root` and every `--project` (a repository can be several folders: its checkout, its worktrees and a clone of it), main thread and subagents, with the time of each call.
- A call goes to the window that holds its time. A call on a branch that names a work (the rule of `--works` above) can only go to a window of that work; one on any other branch goes to the only window that holds its time, and is *ambiguous* when two or more do. A call no window holds is *outside*. A call is in one place only, and the windows plus outside plus ambiguous add up to the total. A call from before `--since` that no window holds is left out and counted apart.

For each window it reports the calls, the context read (input, cache read and cache write tokens), the output, the questions (the `AskUserQuestion` tool calls of the messages, so a question asked in plain text is not counted), the split between main thread and subagents, the usage of each agent type and the number of sessions that made the calls; a window is *partial* when it opens before the first log read. Over the whole period it reports the sessions (a session id, subagents included, with the span from its first call to its last), the units closed inside the span of one session and outside every span, and how many sessions closed 0, 1, 2 and 3 or more units. It decides nothing about which unit a call was *for*: the window is the derivation (trysm-productivity-4), and its coarseness shows in the share of calls that are outside or ambiguous.

`launches` reads two things (work `trysm-productivity`, unit U1):

- `<repo>/edd/review-results/<feature>/<head12>-<n>.json`: for each stored result, the head it reviewed (`binding.head`), the lens rows it was sent and the severity and file of each finding. A launch is *blind* when its rows hold `risk-line`, the second launch that a `Risk:` line naming an item asks for (`skills/role-chain/SKILL.md`). The legacy `odd/review-results/` is not read.
- One read-only `git log` from HEAD: the committer time of each commit and the kind of its last `Risk:` trailer, `none` or items. The text of a trailer is not kept. A head whose commit the history no longer holds is counted apart.

For the commits made on or after `--since` it reports, for the commits with a risk item, one row each (the launches, the blind ones, the findings by severity of the main launches, of the blind launches, and of the blind launches whose file no finding of a main launch of the same head names) and the sums, and the same sums for the commits with `Risk: none` and with no trailer. A finding is *only the blind launch's* by file, not by claim, so the count is an upper bound of what the blind launch added: the file of a location is compared in memory and never printed.

`skills` reads the logs only (work `trysm-productivity`, unit U1). A *run* of a skill is the calls of one session, main thread and subagents, from the call whose message loads the skill with the Skill tool (a skill is known by its name without its plugin, so `trysm:close` and `playbook:close` are `close`; default `audit` and `close`) to the last call before the first of: 30 minutes with no call of the session, a call that loads any other skill, or the end of the session. It reports for each run the minutes, why it ended, the calls, the context read, the questions, the split by role and the subagent usage by agent type (the explorers), and the sums for each skill. A skill the owner starts by typing its command is not a Skill tool call and is not found.

## Guarantees

- Logs are opened read-only; output never contains conversation or tool content. Of a content block the reader decodes only its type, its id and the name of the tool it calls, to count the `AskUserQuestion` calls, and, for a call of the Skill tool, the name of the skill. The review report holds counts, category keys, feature names, months and one date (`launches` also the head of a commit, never a finding's file), and the cost report adds branch names, work names and unit names, and never the text of a finding, a verdict, a location, a command, an output or a file path (the readers do not decode those fields).
- No network access. No built-in prices: unknown cost prints `n/a`, an estimate is marked `~`.
- Unchanged input gives byte-identical output. The only process it starts is `git log` (with `GIT_OPTIONAL_LOCKS=0`), and only for `reviews` and `loop`. `loop` prints IDs, works, dates and counts, never the text of a row.

## Packages

| File | Role |
|---|---|
| `readers.go` | Streaming Claude Code reader, dedupe, normalized `Call` |
| `aggregate.go` | Deterministic totals, ratios, percentiles and groupings |
| `prices.go` | Strict optional price table |
| `reviews.go` | Review results, verifier verdicts and fix rounds, counted by feature and month |
| `history.go` | The two `git log` queries and their parsers |
| `loop.go` | The rows an `audit-learning` commit added, and the later rows of other works |
| `unitcommits.go` | The unit closes and work starts that the history of the specs holds |
| `units.go` | The windows of the closing commits, the assignment of each call to one window, and the session counts |
| `launches.go` | The launches stored for each reviewed commit, joined with its `Risk:` trailer |
| `skillruns.go` | The runs of a skill, cut from the calls of each session |
| `cmd/telemetry` | The `report`, `reviews`, `loop`, `units`, `launches` and `skills` commands |
