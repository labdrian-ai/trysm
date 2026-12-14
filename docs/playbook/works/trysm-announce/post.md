# Post for r/ClaudeCode

Accepted, not posted (trysm-announce-6). Flair: "Built with Claude Code", or the closest the sub offers.

## Title

trysm: a Claude Code plugin that asks before it writes code and holds its builder to a spec

## Body

I built trysm, a Claude Code plugin for one developer, on top of the [playbook](https://github.com/andresfrei/playbook) plugin (not mine). playbook defines a change before it is built and records your decisions; trysm adds agents that build and review it, stored reviews of your commits, and hooks that check some of the steps. It is MIT licensed, and I am looking for people to try it and tell me what breaks.

**What it does**

- **Asks before it writes code.** At the start of each session it adds one rule: read the repository first, and when something that changes the result is still undefined, ask and wait.
- **Holds its builder to a spec.** Launching the `trysm:builder` agent is denied unless the prompt cites a unit of a work spec.
- **Asks for a missing review.** On a branch of a repository that already holds reviews, it stops the agent from finishing, once for each thing a commit lacks, and says which command answers it.
- **Optional role chain.** `/trysm:role-chain` runs builder, sweeper (optional), reviewer and verifier as separate agents.

The hooks catch skipped steps. They are not a security boundary.

**What I measured**

My own small benchmark: on a task whose prompt leaves requirements out, with the rule in the plugin, it asked before editing in 9 of 9 runs and no defect was counted. The cost: on a task meant to leave nothing out, it also asked in 8 of 9. That is 18 runs over three models, measured on 2026-12-10 with trysm 4.3.7 plus the rule, on Claude Code 2.1.340.

**How Claude Code was used**

trysm is built with Claude Code, and uses its own flow: a change is defined with playbook before it is built, and the specs, decisions and review results are in the repository (`docs/playbook/works/`, `edd/review-results/`), so you can read how it went.

**What I learned**

- An earlier release, without the rule, asked first in only 2 of 9 runs of that first task, and in none of the 18 runs did any agent or skill of trysm run. Installing agents did nothing by itself in those runs; a rule loaded at session start is what the model acted on.
- An earlier version still, compared with playbook alone and with gentle-ai on seven small tasks, showed no difference in defects. Read that with care: all three also loaded my own global rules.

**Try it** (Linux only, amd64 or arm64)

```bash
claude plugin marketplace add andresfrei/playbook
claude plugin marketplace add labdrian-ai/trysm
claude plugin install trysm@trysm
```

The third command installs playbook too. The first session downloads the engine that the hooks run, from the GitHub release, and checks its sha256. To remove it: `claude plugin uninstall trysm --prune`.

Repository: https://github.com/labdrian-ai/trysm

If something fails, [open a bug report](https://github.com/labdrian-ai/trysm/issues/new/choose) or reply here.

## Sources

Each statement about trysm, and the line of this repository it comes from.

| Statement | Source |
|---|---|
| Plugin for one developer, on top of playbook; what each one does | `README.md`, line 3 |
| MIT license | `README.md`, "License" |
| Asks before it writes code | `README.md`, "Asks before it writes code" |
| The builder is held to a spec | `README.md`, "Holds its builder to a spec" |
| Asks for a missing review | `README.md`, "Asks for a missing review" |
| Role chain, sweeper optional | `README.md`, "How work flows" |
| The hooks are not a security boundary | `README.md`, "What it does not do" |
| 9 of 9, 8 of 9, 18 runs, date, versions | `../trysm-ask-first/report.md`, "U2: with the rule in the plugin" |
| 2 of 9, no agent or skill of trysm ran | `../trysm-ask-first/report.md`, "U1: as released" |
| No difference on seven tasks, owner's rules loaded | `../peer-benchmark/report.md`, "Correction"; `../../product.md`, "Quality claim" |
| Specs, decisions and review results in the repository | `../` (the works), `edd/review-results/` |
| Linux only, amd64 or arm64; playbook installed with it; engine download and sha256; uninstall | `README.md`, "Install" |
| The three commands | `README.md`, "Install"; run on 2026-12-14 in an empty home |
