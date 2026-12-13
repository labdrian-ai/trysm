# telemetry

Read-only reports over what the agent workflow records: the cost and efficiency of Claude Code session logs, and the yield of the reviews stored in `edd/review-results/` with the fix rounds that follow them.
Standard library only; imports nothing else from this repository.
Design record: `docs/architecture/adr-telemetry-cost-baseline.md`. Ledger: `odd/tasks/telemetry-cost-baseline.md`, at the tag `archive/pre-cleanup-history`.

```bash
cd telemetry
go run ./cmd/telemetry report                 # human tables, default roots
go run ./cmd/telemetry report --json          # the same data as stable JSON
go run ./cmd/telemetry report --prices prices.json --top 5
go run ./cmd/telemetry reviews --repo ..      # review yield and fix rounds of a repository
go run ./cmd/telemetry reviews --repo .. --json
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

## Guarantees

- Logs are opened read-only; output never contains conversation or tool content. The review report holds counts, category keys, feature names, months and one date, and the cost report adds branch names, work names and unit names, and never the text of a finding, a verdict, a location, a command, an output or a file path (the readers do not decode those fields).
- No network access. No built-in prices: unknown cost prints `n/a`, an estimate is marked `~`.
- Unchanged input gives byte-identical output. The only process it starts is `git log` (with `GIT_OPTIONAL_LOCKS=0`), and only for `reviews`.

## Packages

| File | Role |
|---|---|
| `readers.go` | Streaming Claude Code reader, dedupe, normalized `Call` |
| `aggregate.go` | Deterministic totals, ratios, percentiles and groupings |
| `prices.go` | Strict optional price table |
| `reviews.go` | Review results, verifier verdicts and fix rounds, counted by feature and month |
| `history.go` | The two `git log` queries and their parsers |
| `cmd/telemetry` | The `report` and `reviews` commands |
