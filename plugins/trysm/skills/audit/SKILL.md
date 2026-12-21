---
name: audit
description: Audit what sets up Claude in a project, on the owner's request. On its first run it adopts the project; then `auditor` agents read the wiki, the setup and the tools, and one table of findings follows. Argument: wiki, setup, or tools.
argument-hint: "[wiki|setup|tools]"
background: false
license: MIT
metadata:
  author: labdrian-ai
  version: "1.0"
---

<!-- Copied from andresfrei/playbook v5.11.5 (MIT) and changed by labdrian-ai; see NOTICE. -->

## When to use

- The owner runs `/trysm:audit` or asks for an audit, or says yes when you offer one: when the session start recommends it, before a release, when `close` suggests it, or after installing or removing a tool (agent-runs-skills-1).
- The argument picks the parts (one-audit-9): `wiki`, `setup`, or `tools` runs that part alone, with one explorer; with no argument, run all three.

## Rules

- Explore first, propose after (one-audit-6). The explorers are read-only; the owner is asked only when all of them have ended.
- Change nothing tied to a finding until the owner resolves it. Fix what the check lists when it is light, such as a broken link, and, when the wiki part ran, write the line "Last audit" without asking.
- The wiki part reports only contradictions: a statement of a shared page that the code, another page, or a newer decision says otherwise. Skip style and wording. The setup part also reports the limits of the documentation that a piece passes, and proposals to load content on demand.
- Quote both sides with file and line. Say when a side is inferred rather than read.
- Suggest; the owner decides. Turn off or remove no tool unless the owner says so.
- What belongs to the project changes on the owner's yes, with Claude Code's own commands and settings. The level of a piece is the one `startup-context.sh` gives: the project's `MEMORY.md` belongs to the project, though it lives under `~/.claude/projects/`. What belongs to the user's level, such as `~/.claude/CLAUDE.md` or `~/.claude/skills/`, is checked and proposed for, and changed only when the owner asks for it explicitly (one-audit-5).
- Say nothing of a tool that does not collide, and keep no list of tools in the wiki: Claude Code knows what is on.
- Ask one question at a time, with a recommendation, then stop and wait. Ask it with `AskUserQuestion` when available, one question per dialog, recommended option first; ask in text a question that has no options to offer. Its `header` is the question's type, one of these words copied as they are in any language: Session, Accept, Delivery, Load, Record, Finding, Remote, Setup, Product, Technical, Design, Scope, Problem, Clarify; the question and its options stay in the owner's language. When a question asks the owner to approve or judge something they have not seen in this conversation, such as a file, an image, or a list of steps, put its full path or link, or its content, in the question.
- The wiki is a folder of the project, and `<wiki>` below stands for it: run `sh -c '. "${CLAUDE_PLUGIN_ROOT}/scripts/wiki-dir.sh"; wiki_dir .'` from the project's root to read its path, and use that path wherever `<wiki>` appears.

## Steps

Read `references/steps.md` in full before the first step, and do its steps in order: they hold the whole procedure, they launch the agent `auditor`, and the first run reads `references/first-run.md`.

## Output

- The check's result, the one table of findings (contradictions, definitions missing, limits passed, on-demand proposals, skills never used, memory orders, tools that collide, servers that do not connect, plugin behind, automatic update off), a note for each part that failed, how the owner resolved each, what changed and in which file, the lines proposed, and the line "Last audit".
- The table of categories from `/context` when the setup part ran; otherwise the advice to run `/context`.
- A first run ends with the offer of the permissions wizard and the owner's answer.

## Agent names in the plugin

The agents this skill names are `trysm:auditor`, `trysm:builder`, `trysm:reviewer`, `trysm:sweeper`, `trysm:verifier` here. Launch those, not an agent of the same name from another plugin.
