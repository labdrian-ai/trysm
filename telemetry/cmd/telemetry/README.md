# telemetry report

From `telemetry/`, build with `go build -o /tmp/telemetry ./cmd/telemetry`.
Run `telemetry report [--claude-root DIR] [--json] [--top N] [--prices FILE] [--project TEXT] [--works DIR]`.

Defaults are `$HOME/.claude/projects` and top 10.
A missing default root is skipped with a stderr note; an explicit missing root
and no readable source exit 1. Invalid commands/flags exit 2 with usage.
Stats always go to stderr. Logs are read-only; no network is used.

The source that is read prints one stats line on stderr, after its name:
`files=F lines=L calls=C skipped=S no_id=N duplicates=D unreadable_files=U`.
`skipped` counts lines that are not calls (non-assistant, no usage, synthetic
model, malformed JSON). `no_id` counts lines that would be calls but carry no
usable ID (neither `message.id` nor `uuid`). Such a call cannot be deduplicated, so it is
left out of the report and counted under `no_id`, not `skipped`.

Human output shows summary, role, model, agent type, project, source, day, and branch.
Model/agent/project/branch/work/unit rows rank by context descending, then key ascending;
`--top` limits those rows and selects the latest N dates. Other rows show all.
Cost shows recorded dollars and covered calls, or `n/a`, never inferred prices.
With `--prices FILE`, a separate **Est. cost** column appears only if at least
one call was estimated: `~$123.45 (n calls)`, or `-` for unestimated groups.
Recorded costs are never re-estimated. Without a matching price, cost stays
unavailable. No built-in prices are provided.
`--json` emits the library's complete `Report.JSON()` without top truncation.
Only aggregate keys and counts are emitted, never conversation content.

## Branch, work and unit

Every call carries the `gitBranch` of its log line; a line with none is in the branch `(none)`.
`--works DIR` names the folder that holds one folder per work (`docs/playbook/works`); a missing
folder exits 1. It adds the sections **By work** and **By unit** (keys `<work>` and `<work>-uN`,
and `(none)` for what no work or unit owns), and one line with the share of context read on a
branch that names a work and on one that names a unit, with the number of units that have a
figure. In JSON these are `by_work`, `by_unit` and `attribution`; none of them exists without
`--works`. The rule that maps a branch to a work and a unit is in `telemetry/README.md`.

`--project TEXT` keeps only the calls of the projects whose folder name holds TEXT, in every
section, and adds the stderr line `project: calls=K of C` (K kept, C read; the stats line
before it counts every file). No match exits 1.

## Optional price table

Supply a strict JSON file (all four rates are required, finite, and nonnegative):

```json
{"unit":"usd_per_million_tokens","models":{"exact-model-id":{"input":0,"cache_read":0,"cache_write":0,"output":0}}}
```

Model IDs match exactly: no prefixes, wildcards, or case folding. Unknown fields,
duplicate keys, trailing data, and empty model tables are errors. An explicitly
supplied missing or invalid price file exits 1 on stderr. Zero rates are allowed.

Only calls without a recorded cost are eligible. The estimate is
`(Input*input + CacheRead*cache_read + CacheWrite*cache_write + Output*output) / 1e6`.
Reasoning tokens are assumed already included in Output and are not added again.
JSON adds `estimated_cost_usd` and `estimated_calls` only for populated groups;
recorded `cost_usd` and `cost_calls` remain separate. With `--prices`, stderr adds
`prices: models=K estimated_calls=E unpriced_calls=U`; U excludes recorded and
estimated calls. Without `--prices`, output is unchanged.

`testdata/prices.example.json` uses only synthetic fixture model IDs and
**obviously fake placeholder values, not real prices**. Supply your own real
prices; do not use the example for budgeting. From `telemetry/`, try it only
on the synthetic fixtures:

```sh
/tmp/telemetry report --claude-root testdata/claude --prices testdata/prices.example.json
```

Synthetic fixture golden: `go test ./cmd/telemetry -run TestHumanGolden -update`.
The update flag writes only `telemetry/testdata/golden/report.txt`.

# telemetry reviews

Run `telemetry reviews [--repo DIR] [--json] [--top N]`. `--repo` is a repository
(default `.`) whose `edd/review-results/` and git history are read; the folder
must exist, or the command exits 1. Invalid flags exit 2 with the same usage.
Git needs to be installed; a failed `git log` exits 1.

The stats line on stderr is
`reviews: results=R verifier_replies=V other_files=O unreadable_files=U`.
`other_files` are the sweeps, exemptions, sweeper and polisher records, which
are not read; `unreadable_files` could not be read or decoded and count nowhere
else.

Human output shows the summary, the features (the `--top` with most results,
then a note counting the rest), the latest `--top` months, the evidence and
cause of the findings, and the fix commits: the total by round, and by feature
(the `--top` with most commits). `Over the cap` counts commits in a round past
two. Results git does not know are in the month `(undated)`; a fix commit whose
results no longer exist is in the feature `(unknown)`. `--json` emits the
library's complete `ReviewReport.JSON()` without truncation. Only counts,
category keys, feature names and months are emitted, never a finding's text,
location, a command, an output or a path.

Synthetic fixture golden: `go test ./cmd/telemetry -run TestReviewsHumanGolden -update`
writes only `telemetry/testdata/golden/reviews.txt`; the fixtures are
`testdata/repo/edd/review-results/` and `testdata/repo-history.json`.

# telemetry loop

Run `telemetry loop [--repo DIR] [--skip-work NAME]... [--ids] [--json]`. `--repo` is a
repository (default `.`) whose `docs/playbook/works/*/decisions.md` and git history are
read; a missing works folder exits 1, and so does a failed `git log`. `--skip-work` can be
repeated. Invalid flags or an argument exit 2 with the same usage.

The stats line on stderr is `loop: rule_rows=R decision_rows=D`: the rows listed, and the
rows of every `decisions.md` read.

Human output has one line per row that a commit naming `audit-learning` added, oldest
first: the ID, the work, the date, `yes` or `no` for whether its text names `CLAUDE.md` or
`.claude/rules/`, and the number of later rows of other works. `--ids` adds the IDs of those
rows. `--json` emits the library's complete `LoopReport.JSON()` (`later` is always a list).
Only IDs, works, dates, one flag and counts are emitted, never the text of a row.

The tests use a temporary repository and a replaced git reader; there is no golden file.

# telemetry units

Run `telemetry units [--claude-root DIR]... [--repo DIR] [--project TEXT]... [--since YYYY-MM-DD] [--json]`.
`--claude-root` (default `$HOME/.claude/projects`) and `--project` repeat: each root is read in turn, and a call
is kept when its project folder holds any of the texts (all of them with none). `--repo` (default `.`) is the
repository whose `docs/playbook/works` folders and `git log` say when each unit was closed; a missing works
folder or a failed `git log` exits 1. `--since` keeps the units closed on or after the day, and leaves out the
calls before it that no kept window holds. An invalid flag, an argument or a `--since` that is not a day exits
2 with the same usage; a missing log root, or no call that matches the projects, exits 1.

The stats line on stderr is `claude: files=F lines=L calls=C ...` for each root, then
`units: calls=K of C windows=W closed=U works=N` (K kept by the projects, C read, W windows kept by `--since`,
U units the specs wrote as done, N work folders).

Human output has one row for each window (the work, its units, the day it closed, the calls, the context read
and the context for each unit, the questions, the share of the context read by subagents, the sessions that made
the calls and `yes` when the window is partial), the table of calls in a window, outside every window and
ambiguous, and the summary lines: the calls left out by `--since`, the units closed, the sessions with how many
closed 0, 1, 2 and 3 or more units, the units closed per session, and the context read and the questions asked
for each unit. `--json` emits the library's complete `UnitReport.JSON()`, with the opening time of each window and
the usage of each agent type. Only counts, work and unit names, commit hashes and times are emitted, never the
text of a message or of a tool call. The rule that closes a unit and assigns a call is in `telemetry/README.md`.

# telemetry launches

Run `telemetry launches [--repo DIR] [--since YYYY-MM-DD] [--json]`. `--repo` (default `.`) is a repository
whose `edd/review-results/` and git history are read; a missing results folder or a failed `git log` exits 1.
`--since` keeps the reviewed commits made on or after the day. An invalid flag, an argument or a `--since` that
is not a day exits 2 with the same usage.

The stats line on stderr is `launches: commits=C heads=H not_in_history=N before_since=B`: the commits of the
history, the heads kept, the heads whose commit the history no longer holds, and the heads of commits before
`--since`.

Human output has one line for each kind of commit (a risk item, `Risk: none`, no `Risk:` trailer) with its
heads, launches, heads with a blind launch, and the findings as BLOCKER/CRITICAL/WARNING/SUGGESTION of the main
launches, of the blind ones and of the blind ones in a file no main launch names, and then one row for each
commit with a risk item. `--json` emits the library's complete `LaunchReport.JSON()`. Only counts, feature
names, dates and the first 12 characters of a head are emitted, never a finding's text or location.

# telemetry skills

Run `telemetry skills [--claude-root DIR]... [--project TEXT]... [--skill NAME]... [--since YYYY-MM-DD] [--json]`.
`--claude-root` and `--project` repeat and mean what they mean for `units`. `--skill` repeats and names a skill
without its plugin (default `audit` and `close`). `--since` keeps the calls on or after the day. An invalid flag,
an argument or a `--since` that is not a day exits 2 with the same usage; a missing log root, or no call that
matches the projects, exits 1.

The stats line on stderr is one `claude: ...` line for each root and `skills: calls=K of C`.

Human output has one line for each skill (the runs, the calls, the context read, the context for each run, the
context read by subagents and its share) and one row for each run (when it started, the skill, the minutes, why
it ended, the calls, the context, the subagent context, the questions and the context of each agent type).
`--json` emits the library's complete `SkillRunReport.JSON()`. Only counts, skill and agent names and times are
emitted, never the text of a message or the arguments of a skill. The rule that cuts a run is in
`telemetry/README.md`.
