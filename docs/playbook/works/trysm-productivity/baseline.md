# Baseline of trysm-productivity (U1)

Measured on 2026-12-21 with `telemetry` at commit `c80372a9`. It counts the units closed since 2026-12-09 of the works of this repository, and what the sessions that closed them read and asked (trysm-productivity-1, -5). Nothing here is a claim of improvement: it is what the later units are compared with (trysm-productivity-2).

## How it was counted

The three measures and what a count means are the ones the spec accepted (trysm-productivity-5); how the logs and the history were read is in decisions 6 to 9.

- **Unit closed**: its first commit, from `HEAD`, that wrote it as done in the work's `spec.md` (a row of the units table whose state cell starts with `Done`, `Built` or `Closed`, or a progress bullet that opens with the unit and `done` or `built`). Units closed by one commit share one row, one window and the mean of it (trysm-productivity-6). Closed since 2026-12-09: **67 units** in **60 windows**, of 14 works.
- **Calls of a unit**: the calls of every session, main thread and subagents, in the window from the previous closing commit of the work (or the first commit of its spec) to its own; a call on a branch that names another work is not the window's, and a call that two windows of different works hold is *ambiguous* (trysm-productivity-7).
- **Context read**: input, cache read and cache write tokens of those calls. **Questions**: `AskUserQuestion` tool calls among them; a question asked in plain text is not counted, so every figure of questions below is a floor.
- **Units per session**: the units whose closing commit falls inside the span of a session id, from its first call to its last, subagents included.
- **Logs read** (trysm-productivity-8): `~/.claude/projects` and `~/.claude-instances/playbook/projects`, the folders that hold `labdrian-sdd-overlay` (checkout and worktrees) or `trysm-procedural` (the clone where procedural-memory was built); calls from 2026-08-05 13:29Z to 2026-12-21 17:55Z. The logs are live: a later run reads more calls, which go to *outside*; the windows do not change.

Commands, from `telemetry/` (`go build -o /tmp/telemetry ./cmd/telemetry`), with `R="--claude-root ~/.claude/projects --claude-root ~/.claude-instances/playbook/projects --project labdrian-sdd-overlay --project trysm-procedural --since 2026-12-09"`:

```sh
/tmp/telemetry units $R --repo ..          # the three measures, the windows and the sessions
/tmp/telemetry skills $R                   # the runs of audit and close
/tmp/telemetry launches --repo .. --since 2026-12-09   # the review launches of each commit
```

## The three measures

| Measure | Value |
|---|---|
| Units closed | 67, in 90 sessions of the period (49 sessions closed 0 units, 32 closed 1, 4 closed 2, 5 closed 3 or more) |
| Units closed per session | 0.74 (67 units inside a session, 0 outside any) |
| Context read per closed unit | mean 17.9M, median 11.1M, P90 27.5M tokens (each unit counted at the mean of its window) |
| Questions the agent asks the owner per unit | 2.22 (149 questions in 67 units; 40 of the units had none) |

Where the calls went (the check of U1: the windows plus what no window holds are the total, and a call is in one place only):

| Calls | Count | Context read | Share of the context |
|---|---|---|---|
| In a window | 7311 | 1.2B | 80.4% |
| Outside every window | 1501 | 209M | 14.0% |
| Ambiguous (two works' windows hold it) | 634 | 82.8M | 5.6% |
| Total of the period | 9446 | 1.49B | 100% |

105967 calls from before 2026-12-09 that no window holds are left out of all of it. The windows hold 77% of the calls and 80% of the context of the period, against the 11% of the calls that carried a unit by the branch name alone (the spec's figure, for the playbook instance only); the rest is the sessions that define, close and audit, and the days between works.

## Per unit

One row for each window. *Sub* is the share of the context read by subagents, and *largest* the subagent type that read most. A row with 0 calls is a unit closed at the commit that defined the work or in the same minutes as the previous one.

| Work | Units | Closed | Calls | Context | Context per unit | Questions | Per unit | Sub | Largest subagent |
|---|---|---|---|---|---|---|---|---|---|
| edd-rename | U1 | 2026-12-09 | 26 | 1.94M | 1.94M | 0 | 0.0 | 0% | - |
| procedural-memory | U1 | 2026-12-09 | 0 | 0 | 0 | 0 | 0.0 | - | - |
| procedural-memory | U2 | 2026-12-09 | 48 | 8.45M | 8.45M | 0 | 0.0 | 8% | Explore 704k |
| procedural-memory | U3 | 2026-12-09 | 48 | 13.4M | 13.4M | 0 | 0.0 | 0% | trysm:verifier 30k |
| procedural-memory | U4 | 2026-12-09 | 114 | 15.5M | 15.5M | 0 | 0.0 | 6% | trysm:reviewer 868k |
| procedural-memory | U5 | 2026-12-09 | 96 | 15.1M | 15.1M | 0 | 0.0 | 8% | trysm:reviewer 1.16M |
| edd-rename | U2, U3, U4, U5, U6, U7 | 2026-12-09 | 544 | 73.5M | 12.3M | 0 | 0.0 | 24% | trysm:builder 10.1M |
| procedural-memory | U6 | 2026-12-09 | 89 | 17M | 17M | 0 | 0.0 | 6% | trysm:reviewer 1.03M |
| procedural-memory | U7 | 2026-12-09 | 120 | 12.3M | 12.3M | 0 | 0.0 | 12% | trysm:reviewer 885k |
| remove-longterm-mem | U1 | 2026-12-09 | 0 | 0 | 0 | 0 | 0.0 | - | - |
| remove-longterm-mem | U2 | 2026-12-09 | 62 | 14.2M | 14.2M | 0 | 0.0 | 0% | - |
| procedural-memory | U8, U9 | 2026-12-09 | 306 | 54.9M | 27.5M | 0 | 0.0 | 3% | playbook:auditor 1.61M |
| remove-longterm-mem | U3 | 2026-12-09 | 145 | 30.4M | 30.4M | 0 | 0.0 | 0% | - |
| remove-longterm-mem | U4 | 2026-12-09 | 547 | 112M | 112M | 0 | 0.0 | 75% | general-purpose 75M |
| remove-longterm-mem | U5 | 2026-12-09 | 129 | 30.3M | 30.3M | 0 | 0.0 | 98% | general-purpose 29.7M |
| edd-rename | U8 | 2026-12-09 | 233 | 25M | 25M | 3 | 3.0 | 11% | playbook:reviewer 2.02M |
| edd-rename | U9 | 2026-12-09 | 174 | 21.6M | 21.6M | 2 | 2.0 | 36% | playbook:reviewer 7.73M |
| trysm-launch | U11 | 2026-12-10 | 64 | 12.5M | 12.5M | 2 | 2.0 | 67% | playbook:reviewer 8.4M |
| trysm-ask-first | U1 | 2026-12-10 | 0 | 0 | 0 | 0 | 0.0 | - | - |
| trysm-ask-first | U2 | 2026-12-10 | 57 | 9.82M | 9.82M | 0 | 0.0 | 0% | - |
| remove-longterm-mem | U6, U7 | 2026-12-10 | 245 | 53.2M | 26.6M | 0 | 0.0 | 86% | general-purpose 45.6M |
| remove-longterm-mem | U8 | 2026-12-10 | 53 | 8M | 8M | 0 | 0.0 | 0% | - |
| remove-longterm-mem | U9 | 2026-12-10 | 41 | 11.1M | 11.1M | 0 | 0.0 | 0% | - |
| remove-longterm-mem | U10 | 2026-12-10 | 15 | 5.03M | 5.03M | 0 | 0.0 | 0% | - |
| trysm-cleanup | U1 | 2026-12-11 | 35 | 3.88M | 3.88M | 5 | 5.0 | 0% | - |
| trysm-cleanup | U15 | 2026-12-11 | 76 | 9.76M | 9.76M | 3 | 3.0 | 28% | playbook:reviewer 2.75M |
| trysm-cleanup | U2 | 2026-12-11 | 22 | 2.36M | 2.36M | 1 | 1.0 | 0% | - |
| trysm-cleanup | U3 | 2026-12-11 | 100 | 17.7M | 17.7M | 2 | 2.0 | 33% | playbook:reviewer 5.9M |
| trysm-cleanup | U4 | 2026-12-11 | 147 | 27.8M | 27.8M | 2 | 2.0 | 0% | claude-code-guide 127k |
| trysm-cleanup | U5 | 2026-12-11 | 109 | 16.2M | 16.2M | 3 | 3.0 | 0% | - |
| trysm-cleanup | U10 | 2026-12-12 | 190 | 43.1M | 43.1M | 2 | 2.0 | 0% | - |
| trysm-cleanup | U11 | 2026-12-12 | 151 | 33.1M | 33.1M | 1 | 1.0 | 0% | - |
| trysm-cleanup | U14 | 2026-12-12 | 98 | 14.6M | 14.6M | 1 | 1.0 | 0% | - |
| telemetry | U1 | 2026-12-13 | 46 | 4.27M | 4.27M | 1 | 1.0 | 0% | - |
| telemetry | U2 | 2026-12-13 | 36 | 3.7M | 3.7M | 2 | 2.0 | 0% | - |
| telemetry | U3 | 2026-12-13 | 17 | 2.65M | 2.65M | 1 | 1.0 | 0% | - |
| trysm-launch-gaps | U1 | 2026-12-14 | 23 | 1.34M | 1.34M | 2 | 2.0 | 3% | web-fetch 37.8k |
| trysm-launch-gaps | U4 | 2026-12-14 | 98 | 9.69M | 9.69M | 0 | 0.0 | 0% | - |
| trysm-announce | U1 | 2026-12-14 | 8 | 988k | 988k | 0 | 0.0 | 0% | - |
| trysm-first-use | U1 | 2026-12-15 | 42 | 4.34M | 4.34M | 2 | 2.0 | 0% | - |
| trysm-first-use | U2 | 2026-12-15 | 54 | 7.64M | 7.64M | 1 | 1.0 | 0% | - |
| trysm-first-use | U3 | 2026-12-15 | 78 | 8.88M | 8.88M | 1 | 1.0 | 0% | - |
| self-improvement-loop | U1 | 2026-12-15 | 54 | 4.88M | 4.88M | 2 | 2.0 | 20% | general-purpose 996k |
| self-improvement-loop | U2 | 2026-12-15 | 5 | 817k | 817k | 1 | 1.0 | 0% | - |
| self-improvement-loop | U3 | 2026-12-15 | 24 | 4.77M | 4.77M | 2 | 2.0 | 0% | - |
| builder-guard-fail-closed | U1 | 2026-12-16 | 15 | 1.42M | 1.42M | 0 | 0.0 | 0% | - |
| builder-guard-fail-closed | U2 | 2026-12-16 | 24 | 3.95M | 3.95M | 0 | 0.0 | 0% | - |
| procedural-memory | U10 | 2026-12-16 | 27 | 7.44M | 7.44M | 0 | 0.0 | 0% | - |
| procedural-memory | U11 | 2026-12-16 | 0 | 0 | 0 | 0 | 0.0 | - | - |
| trysm-efficiency | U9 | 2026-12-16 | 1867 | 312M | 312M | 101 | 101.0 | 6% | playbook:reviewer 12.6M |
| trysm-efficiency | U10 | 2026-12-16 | 56 | 7.87M | 7.87M | 2 | 2.0 | 0% | - |
| trysm-standalone | U1 | 2026-12-20 | 32 | 2.97M | 2.97M | 1 | 1.0 | 0% | - |
| trysm-standalone | U2 | 2026-12-20 | 103 | 14.1M | 14.1M | 0 | 0.0 | 33% | playbook:reviewer 4.61M |
| trysm-standalone | U3 | 2026-12-20 | 52 | 5.66M | 5.66M | 0 | 0.0 | 0% | - |
| trysm-standalone | U4 | 2026-12-20 | 43 | 4.81M | 4.81M | 0 | 0.0 | 0% | - |
| trysm-standalone | U5 | 2026-12-20 | 57 | 6.84M | 6.84M | 0 | 0.0 | 0% | - |
| trysm-standalone | U6 | 2026-12-20 | 108 | 14.1M | 14.1M | 0 | 0.0 | 31% | playbook:reviewer 4.34M |
| trysm-standalone | U6b | 2026-12-20 | 143 | 20.2M | 20.2M | 1 | 1.0 | 35% | playbook:reviewer 7.01M |
| trysm-standalone | U7 | 2026-12-20 | 78 | 9.15M | 9.15M | 0 | 0.0 | 22% | playbook:reviewer 2.05M |
| trysm-standalone | U8 | 2026-12-21 | 137 | 18.7M | 18.7M | 2 | 2.0 | 0% | - |


## Checks

| Check | Result |
|---|---|
| The windows plus outside plus ambiguous are the total, and no call is in two places | Holds for calls (7311 + 1501 + 634 = 9446), context read, output and questions on these logs; `TestUnitsReconcileWithTheTotal` and `TestUnitAssignment` hold it on a fixture with a call at the start and the end of a window, in two windows and in none |
| The same report run twice prints the same numbers | The JSON of two runs over the same logs has the same sha256 (`c67f5034…4751`); `TestUnitReportDoesNotDependOnTheOrderOfTheCalls` also holds it over 20 shuffles of the calls |
| Three units picked by hand match their session transcripts | See below: two match to the token and one to one call, which the rule leaves out |
| `go test ./...` in `telemetry/`, gofmt of Go 1.21, `go vet` and staticcheck of Go 1.26.1 | Pass |

The three units were recounted with `jq` over the raw logs, not with the reader: the assistant lines of the window `(opened, closed]`, one call for each message id of a file (the last line of the id), summing input, cache read and cache write tokens, and counting the distinct ids of `AskUserQuestion` blocks.

| Unit | Window | Tool: calls / context / questions | By hand: calls / context / questions |
|---|---|---|---|
| telemetry U2 | 2026-12-13 04:35:37Z to 19:16:16Z | 36 / 3,700,747 / 2 | 36 / 3,700,747 / 2 |
| trysm-standalone U3 | 2026-12-20 03:50:31Z to 04:01:25Z | 52 / 5,658,840 / 0 | 52 / 5,658,840 / 0 |
| trysm-first-use U1 | 2026-12-15 02:47:44Z to 03:36:06Z | 42 / 4,337,125 / 2 | 43 / 4,470,785 / 2 |

The call that differs is the one on the branch `feat/trysm-announce-linkedin` (133,660 tokens), a branch of another work: the rule gives it to no window of trysm-first-use. The first run of the by-hand count, which filtered by time before it dropped repeated lines, differed by one call in telemetry U2 for another reason: a message logged over several lines is dated by its last line, as `telemetry report` has always done, and the first line of one fell inside the window while its last line fell after the commit.

How rough is the derivation (trysm-productivity-4)? Of the units that the specs write as done since 2026-12-09, it found 67 in 60 windows; it does not find trysm-launch-gaps U2 and U3 and trysm-announce U2 to U4, whose specs record them in a sentence that is neither a table cell nor a bullet that opens with the unit. 15.9% of the calls of the period (14.0% of the context) are outside every window and 6.7% (5.6%) are ambiguous. By construction the first holds what no window of the work of its branch holds: the sessions that define a work before its first closed unit, close it or audit after its last, and the work of a branch that has no closed unit; its composition was not measured. The second holds the calls on a branch that names no work while two works were open. The `Unit:` trailer is not needed to run the baseline; whether it would shrink the outside share is for the units that follow.

## Evidence of the three candidate families

### The split of work between subagents

Inside the windows the main thread read 946M (79%) and the subagents 251M (21%).

| Agent | Calls | Context read | Share of the window context |
|---|---|---|---|
| main | 5558 | 946M | 79.1% |
| general-purpose | 725 | 152M | 12.7% |
| playbook:reviewer | 498 | 66.6M | 5.6% |
| trysm:reviewer | 306 | 12.4M | 1.0% |
| trysm:builder | 68 | 10.1M | 0.8% |
| Explore | 58 | 5.03M | 0.4% |
| playbook:auditor | 49 | 2.7M | 0.2% |
| claude-code-guide | 11 | 940k | 0.1% |
| web-fetch | 21 | 566k | 0.0% |
| trysm:verifier | 12 | 235k | 0.0% |
| trysm:sweeper | 5 | 85.3k | 0.0% |

By unit: the *Sub* and *Largest subagent* columns of the table above.

**Hand-read sample of `general-purpose` runs.** The frame is every run of agent type `general-purpose` of the playbook instance in these folders: 21 runs, 1,129 calls, 192.8M of context read. It is the figure the spec quoted (193M in 1.13k calls), and there are 21 runs, so the sample of 20 is the whole of them; 152M of the 192.8M is inside the windows (the 725 calls of the agent table above), and the rest ran before 2026-12-09 or outside a window. Each was read by its description and the opening of its prompt, and put in one category; the table has counts, calls and context, and no text.

| What the run did | Runs | Calls | Context read |
|---|---|---|---|
| Built a unit of a work in a worktree (remove-longterm-mem U4, U5, U6 and U7) | 3 | 623 | 137.4M |
| Migrated or fixed Go tests after a production change | 4 | 182 | 19.4M |
| Rewrote documents (README, spec wording) | 3 | 135 | 14.0M |
| Swept or reviewed commits as the sweeper or reviewer role | 3 | 80 | 13.4M |
| Read the works to find what repeats (audit-learning, procedure-learning, recounts) | 7 | 92 | 7.3M |
| Researched public tools | 1 | 17 | 1.3M |

The three unit builds are 71% of what `general-purpose` read, and the largest of them (U4, 343 calls, 74M) is 38%. `trysm:builder` read 10.1M in 68 calls inside the windows.

### The review launches of a commit

Commits made since 2026-12-09 that have stored reviews (BLOCKER/CRITICAL/WARNING/SUGGESTION): the second launch of a commit with a risk item is the blind one (`risk-line`). 19 heads were not found in the history and 716 are older than the day.

| Commits | Heads | Launches | Heads with a blind launch | Main launches' findings | Blind launches' findings | Only the blind launch's | Heads with only-blind findings |
|---|---|---|---|---|---|---|---|
| With a risk item | 57 | 84 | 27 | 0/3/112/118 | 0/0/28/35 | 0/0/4/10 | 10 (0 with a BLOCKER or CRITICAL) |
| `Risk: none` | 5 | 5 | 0 | 0/0/5/15 | - | - | - |

A finding is counted as only the blind launch's when no finding of a main launch of the same head names the same file, so the figure is an upper bound of what the blind launch added; the 57 rows, one for each commit with a risk item, are the output of `telemetry launches`. The three CRITICAL findings are in one commit (skills-odd-wording, 2026-12-10), and the main launch found them. Reviewers read 79M in the windows (`playbook:reviewer` 66.6M, `trysm:reviewer` 12.4M); the agent type does not say which launch was blind, so the cost of the blind launches is not measured, only bounded: 27 of 84 launches are blind.

### The cost of `audit` and `close`

A run is cut as decision 9 says. 19 runs since 2026-12-09, found by the Skill tool; a skill the owner typed as a command would not be found.

| Skill | Runs | Calls | Context read | Per run | Read by subagents | Questions |
|---|---|---|---|---|---|---|
| audit | 5 | 531 | 63.5M | 12.7M | 32.6M (51%) | 44 |
| close | 14 | 608 | 89.8M | 6.41M | 23.6M (26%) | 39 |

| Started | Skill | Minutes | Ended by | Calls | Context read | By subagents | Questions | Subagents (context) |
|---|---|---|---|---|---|---|---|---|
| 2026-12-09 19:53Z | close | 21 | idle | 80 | 9.54M | 3.98M | 4 | playbook:reviewer 3.98M |
| 2026-12-10 12:43Z | close | 69 | session-end | 111 | 23.5M | 8.4M | 3 | playbook:reviewer 8.4M |
| 2026-12-10 13:55Z | close | 25 | session-end | 58 | 5.87M | 1.84M | 3 | playbook:reviewer 1.84M |
| 2026-12-10 14:25Z | audit | 73 | session-end | 146 | 18.7M | 11.2M | 16 | playbook:auditor 11.2M |
| 2026-12-10 20:47Z | close | 58 | session-end | 33 | 6.21M | 1.48M | 3 | playbook:reviewer 1.48M |
| 2026-12-12 22:28Z | close | 10 | next-skill | 13 | 959k | 0 | 2 | - |
| 2026-12-12 22:39Z | audit | 14 | next-skill | 98 | 7.67M | 5.5M | 5 | playbook:auditor 5.5M |
| 2026-12-13 20:38Z | close | 89 | next-skill | 38 | 7.76M | 0 | 1 | - |
| 2026-12-13 22:08Z | audit | 26 | idle | 79 | 9.59M | 3.51M | 7 | playbook:auditor 3.51M |
| 2026-12-14 18:48Z | close | 11 | idle | 38 | 3.05M | 718k | 2 | playbook:reviewer 718k |
| 2026-12-14 22:57Z | close | 11 | session-end | 21 | 2.26M | 0 | 2 | - |
| 2026-12-15 13:54Z | close | 11 | session-end | 20 | 1.38M | 0 | 2 | - |
| 2026-12-15 16:18Z | close | 18 | idle | 46 | 9.61M | 0 | 3 | - |
| 2026-12-16 13:54Z | close | 11 | next-skill | 27 | 3.57M | 1M | 3 | playbook:reviewer 1M |
| 2026-12-16 14:10Z | audit | 21 | session-end | 102 | 13.9M | 8.59M | 8 | playbook:auditor 8.59M |
| 2026-12-16 16:50Z | close | 20 | session-end | 15 | 4.07M | 0 | 2 | - |
| 2026-12-16 18:26Z | close | 25 | idle | 88 | 10.3M | 6.18M | 7 | playbook:reviewer 4.41M; general-purpose 1.77M |
| 2026-12-21 15:49Z | close | 3 | next-skill | 20 | 1.78M | 0 | 2 | - |
| 2026-12-21 15:52Z | audit | 80 | next-skill | 106 | 13.6M | 3.8M | 8 | trysm:auditor 3.8M |

The runs read 153M together, 10% of the context of the period; some of it is also in a window, since a close runs at the end of a unit.

## The guards of the work (trysm-productivity-2)

What a later change must not raise, over the same period:

| Guard | Baseline |
|---|---|
| Context read per unit | mean 17.9M, median 11.1M (table above) |
| Severe findings (BLOCKER, CRITICAL) per unit | 3 CRITICAL and 0 BLOCKER in the 57 commits with a risk item since 2026-12-09, all in one commit that is not a unit of a work; 0 in the 67 units, and none in the 5 commits with `Risk: none` |
| Fix rounds per unit | 14 commits with a `Review-Fix:` trailer since 2026-12-09 (0.21 per unit); `telemetry reviews` counts 28 since 2026-12-05, 23 in round 1, 5 in round 2 and none over the cap |

## What is not measured

- Questions asked in plain text, the owner's own time, and money (trysm-productivity-1, out of scope). The questions here are a floor.
- The units that a spec records in another way (trysm-launch-gaps U2 and U3, trysm-announce U2 to U4), and any unit closed on a branch that `HEAD` does not hold.
- Which launch of a review was blind, in tokens: the agent type is the same. The blind launches are told apart by the lens row `risk-line` in the stored result, which is what `launches` uses.
- What the main thread read when it was not in a window: 14% of the context is outside every window, and 5.6% is ambiguous.
- A run of `audit` or `close` started by typing its command.

## Reading of the numbers (Proposed, for the definition of U2)

The spec says the units after U1 are defined from these numbers, in the order of their gain, and that a family the numbers do not justify closes without building. The sizes, in the context read over the same period, are:

| Family | What the numbers show | Size |
|---|---|---|
| Split of work between subagents | Subagents read 21% of the context of the windows; `general-purpose` is 60% of that, and 3 of its 21 runs, unit builds in a worktree, are 71% of the 192.8M the 21 read; `trysm:builder` read 10.1M in 68 calls | 251M by subagents, 137M in the 3 builds |
| `audit` and `close` | 19 runs read 153M, 10% of the period; an `audit` run reads 12.7M and half of it is its explorers, a `close` run reads 6.4M | 153M |
| Review launches of a commit | 84 launches for 57 commits with a risk item, 27 of them blind; the blind launch reported 14 findings no main launch's file names (4 WARNING, 10 SUGGESTION, 0 severe), in 10 of the 27 commits; reviewers read 79M, and 32% of the launches are blind, which bounds the cost of the blind ones near 25M | at most 79M, about 25M for the blind launches |

All of this sits beside the main thread, which read 79% of the context of the windows (946M) and is outside the three families (trysm-productivity-3). Which family to build first, and whether any is worth building, is the owner's to decide when U2 is defined.
