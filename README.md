# trysm

trysm is a plugin for one developer who works with Claude Code, or, as [experimental](#codex-cli-experimental), with Codex CLI. It defines a change before it is built and records your decisions, adds agents that build and review it, a stored review for each commit, and hooks that check some of the steps. The part that defines, closes and audits a change is copied from [andresfrei/playbook](https://github.com/andresfrei/playbook) (MIT); see [NOTICE](NOTICE).

## What it does

This page describes the plugin for Claude Code; [Codex CLI](#codex-cli-experimental) says how the one for Codex is installed and where it differs.

Once installed, with nothing else to do:

- **Indexes your skills.** On each prompt it writes `.atl/skill-registry.md` in the project: the skills there are and when each applies.
- **Holds its builder to a spec.** Launching `trysm:builder` is denied unless the prompt cites a unit of a work spec.
- **Briefs its builder.** It adds the minimalism and anti-generic-design contracts to the prompt of `trysm:builder`, and of no other agent.
- **Asks for a missing review.** On a branch of a repository that already holds reviews (`edd/review-results/`, or the legacy `odd/review-results/`), it stops the agent from finishing, once for each thing a commit lacks, and says which command answers it.
- **Marks who approved a skill.** An agent can approve a skill only under an `agent:` approver label.
- **Asks before it writes code.** At the start of each session it adds one rule: before writing code the agent reads the repository, and when something that changes the result is still undefined, it asks and waits.
- **Prints its rules.** At the start of each session it also prints the rules of how the agent works with you (reply in your language, define before code, record each decision, ask before what cannot be undone) and the README of the project's wiki, `docs/trysm/` or, in a project that already holds it, `docs/playbook/`.
- **Asks before a delivery.** `git push`, `gh pr create`, `gh pr merge`, a `gh release` that writes, and a `gh api` write to a pull request, a merge or a release ask you first; a commit that changes the wiki is denied when the check of the wiki fails.
- **Names its builder.** When your build mode is `builder`, one line tells the session to launch `trysm:builder` and not the `builder` of another plugin.

When you ask for it:

- **Define, close and audit a change:** `/trysm:define` writes the spec and the decisions before the code, `/trysm:close` checks the build against them, and `/trysm:audit` reads the wiki, the setup and the tools. `/trysm:release`, `/trysm:permissions`, `/trysm:presets`, `/trysm:suggest` and `/trysm:update` are the other five.
- **Build and review with separate agents:** builder, sweeper, reviewer and verifier, with `/trysm:role-chain`. See [How work flows](#how-work-flows).
- **Review each commit:** `trysm review bind`, `record`, `exempt` and `check` store every result under `edd/review-results/`, and read the legacy `odd/review-results/` of a repository that still has one.
- **Skills** for test-first work, commits and pull requests, security review, dual blind review, and writing skills.
- **An output style**, off until you pick it.

What it does not do: its hooks catch skipped steps; they are not a security boundary, and without the engine the hooks that judge an agent or a review do nothing, while the rules, the check of the wiki and the question before a delivery need no engine. How the agent talks comes from those rules and your own `CLAUDE.md`.

## Install

You need Claude Code 2.1.337 or later on Linux (amd64 or arm64). The plugin needs no other plugin. trysm has an experimental one for [Codex CLI](#codex-cli-experimental) too.

```bash
claude plugin marketplace add labdrian-ai/trysm
claude plugin install trysm@trysm
```

**If you installed trysm before it carried the playbook layer:** it installed `playbook@playbook` with it, and that plugin stays after the update. While it is enabled beside trysm, both print the rules and both ask before a delivery. `claude plugin prune` removes the copy that trysm installed and nothing needs now, `claude plugin uninstall playbook@playbook` removes one you installed yourself, and `claude plugin marketplace remove playbook` removes its marketplace if you added it for trysm. trysm does not detect it.

The first session after an install or an update downloads the engine, which the hooks run, for your machine's architecture and checks its sha256.

To update:

```bash
claude plugin update trysm@trysm      # applies in the next session, or after /reload-plugins
```

To remove it:

```bash
claude plugin uninstall trysm
claude plugin marketplace remove trysm
```

The `.atl/` folder with the skill registry stays in each project you used it in, and the state of the commands (workflows, review bindings, role chains) stays in `$XDG_STATE_HOME/trysm`, `~/.local/state/trysm` by default; delete both by hand. Claude Code keeps its cached copy of the plugin until its own cleanup.

To go back to an earlier release, such as v4.0.0, add the marketplace at its tag. It stays on that release until you add `labdrian-ai/trysm` again the same way.

```bash
claude plugin uninstall trysm
claude plugin marketplace remove trysm
claude plugin marketplace add labdrian-ai/trysm#trysm--v4.0.0
claude plugin install trysm@trysm
```

The plugin brings an output style that stays off until you pick it: run `/output-style` and choose `trysm:trysm`.

## Codex CLI (experimental)

trysm also ships a plugin for [Codex CLI](https://github.com/openai/codex). It is experimental: it was tested against a simulated model on codex-cli 0.167.0, some of what this section says of Codex was only read in its source, and no run with a real model has been made. Linux only (amd64 or arm64).

```bash
codex plugin marketplace add labdrian-ai/trysm
codex plugin add trysm@trysm
```

Then, in a Codex session:

1. Trust the plugin's hooks with `/hooks`.
2. Run the skill `$trysm:codex-setup`. After your yes it writes to your Codex home (`~/.codex`, or `$CODEX_HOME`) the agents and the command rules, which a plugin of Codex cannot carry.
3. Start a new session.

Where this page writes `/trysm:<name>`, Codex has `$trysm:<name>`; the agent `trysm:builder` is `trysm-builder`; and the line `Build mode:` goes in the project's `AGENTS.md` or in the `AGENTS.md` of your Codex home. Codex does not put the command `trysm` on the `PATH`: it is `bin/trysm` in the folder of the plugin, which the agent is told at the start of each session.

To update:

```bash
codex plugin marketplace upgrade trysm
codex plugin add trysm@trysm
```

The first command alone installs a new version only when the branch `main` of this repository has moved since your last upgrade. Codex also runs it by itself as it starts, so the plugin can change with no command of yours. After each update:

1. Trust the hooks again with `/hooks`.
2. Run `$trysm:codex-setup` again: nothing tells that the files it wrote are old.
3. Start a new session.

Until the hooks are trusted none runs, so only the plain forms of a delivery ask, and only once the rules are installed. Codex has no way back to an earlier version: each install takes the newest one published.

To remove it, first run `$trysm:codex-setup` and ask it to remove its files, while the plugin, which holds its script, is still installed. It leaves, and names, a file you changed by hand or that it did not write: delete by hand the ones you do not want, since Codex keeps loading them. Then:

```bash
codex plugin remove trysm@trysm
codex plugin marketplace remove trysm
```

As with Claude Code, the `.atl/` folders and the state of the commands stay; so does `plugins/data/trysm-trysm/` in your Codex home, where the engine is. Delete them by hand.

Not shipped for Codex:

- the skills `permissions`, `presets` and `update`;
- in `audit`, the parts `setup` and `tools`; in `audit-learning`, the reading of your dialogs;
- an output style.

Weaker than in Claude Code:

- When Codex encrypts the message that launches the builder, the builder guard cannot read it and lets the launch go on with a warning; only the builder's own text then holds it to a `Spec:` line. The guard tells such a message by its shape, and no real one has been seen.
- The builder gets one of the two contracts, the minimalism or the anti-generic-design one, and which one can change from one launch to the next; when its message cannot be read, it gets neither.
- `reviewer`, `verifier` and `auditor` are kept from editing only by their text, and they get the project's `AGENTS.md`.

A hook of Codex cannot ask you, so before a delivery the command rules make Codex ask for the plain form of a push, a pull request, a merge or a release, and the hook denies the other forms it recognises, and every form while the rules are missing as a session starts. Under the approval policy `never` Codex cannot ask, so the hook denies every delivery and you run it yourself. The limits of that question:

- `coproc git push` and `exec git push` are not recognised as a delivery and run unasked.
- Text written to a shell that is already open reaches no hook.
- In a shell other than sh, bash or zsh, no rule is compared, so a plain delivery runs unasked.
- A rules file that does not parse makes Codex drop your rules, while trysm still counts them as present, so a plain delivery runs unasked.
- A `rules/trysm.rules` that the setup left alone, changed by hand or your own, counts as present too, so a plain delivery it has no rule for runs unasked.
- A `prompt` rule asks the reviewer you configured in Codex, which may not be you.

[docs/reference.md](docs/reference.md) has the detail, under `engine plugin-generate`.

## Use it

Define a change with `/trysm:define`, build it, and close it with `/trysm:close`. To have the role agents build a risky unit, set the line `Build mode: builder` in `~/.claude/CLAUDE.md` or in `CLAUDE.local.md` and type `/trysm:role-chain`: the line alone does not load the skill.

## How work flows

A risky unit of an accepted spec runs through the role chain (`skills/role-chain/SKILL.md`), which `/trysm:role-chain` loads:

```
builder → [sweeper] → reviewer → verifier
```

1. **Builder** implements one unit test-first (RED, GREEN, refactor) from a brief, commits it with a `Risk:` line, and records its evidence. The main session verifies it with the tests and the diff.
2. **Sweeper** (optional) removes what the commit left dead: removed names still mentioned, new analyzer findings, untracked files.
3. **Reviewer** reads one commit in a detached worktree (`trysm review bind`) and returns findings as JSON, which `trysm review record` stores. A commit whose `Risk:` line names a high-risk item gets a second, blind reviewer on another model. Docs-only commits are exempted with `trysm review exempt`, and `trysm review check` says whether every commit of a branch is covered. A reviewer may send the work back to the builder (rework).
4. **Verifier** runs the checks it is given, reproduces the findings it is sent, and ends the chain; push, pull request and merge stay your decisions.

Every finding is resolved: a warning is fixed before delivery, a suggestion is carried to the next batch, and a fix that needs design goes back to the owner.

## More

- [docs/reference.md](docs/reference.md): every command and hook.
- [docs/development.md](docs/development.md): run trysm from a clone, its TUI, the vendor overlay, releases and the update cycle.

## License

trysm is released under the MIT license ([LICENSE](LICENSE)). Some skills keep the license they came with or come from third parties; [NOTICE](NOTICE) lists each one.
