---
name: audit
description: Audit a project's wiki, on the owner's request. On its first run it adopts the project; then an `auditor` agent reads the wiki, and one table of findings follows.
background: false
license: MIT
metadata:
  author: labdrian-ai
  version: "1.0"
---

<!-- Copied from andresfrei/playbook v5.11.5 (MIT) and changed by labdrian-ai; see NOTICE. -->

`<plugin>` stands for the folder of the trysm plugin, two folders above the folder of this SKILL.md, whose path Codex gives; write that absolute path in its place in commands.

## When to use

- The owner runs `$trysm:audit` or asks for an audit, or says yes when you offer one: when the session start recommends it, before a release, or when `close` suggests it (agent-runs-skills-1).

## Rules

- Explore first, propose after (one-audit-6). The explorer is read-only; the owner is asked only when it has ended.
- Change nothing tied to a finding until the owner resolves it. Fix what the check lists when it is light, such as a broken link, and write the line "Last audit" without asking.
- The audit reports only contradictions: a statement of a shared page that the code, another page, or a newer decision says otherwise. Skip style and wording.
- Quote both sides with file and line. Say when a side is inferred rather than read.
- Suggest; the owner decides.
- What belongs to the project changes on the owner's yes. What belongs to the user's level, such as `~/.codex/AGENTS.md`, is checked and proposed for, and changed only when the owner asks for it explicitly (one-audit-5).
- Ask one question at a time, with a recommendation, then stop and wait. Ask it in text, in your reply, with its options numbered and the recommended one first; ask with no options a question that has none to offer. Start the question with its type, one of these words copied as they are in any language: Session, Accept, Delivery, Load, Record, Finding, Remote, Setup, Product, Technical, Design, Scope, Problem, Clarify; the question and its options stay in the owner's language. When a question asks the owner to approve or judge something they have not seen in this conversation, such as a file, an image, or a list of steps, put its full path or link, or its content, in the question.
- The wiki is a folder of the project, and `<wiki>` below stands for it: run `sh -c '. "<plugin>/scripts/wiki-dir.sh"; wiki_dir .'` from the project's root to read its path, and use that path wherever `<wiki>` appears.

## Steps

Read `references/steps.md` in full before the first step, and do its steps in order: they hold the whole procedure, they launch the agent `auditor`, and the first run reads `references/first-run.md`.

## Output

- The check's result, the one table of findings (contradictions, definitions missing), a note when the explorer failed, how the owner resolved each, what changed and in which file, the lines proposed, and the line "Last audit".

## Agent names in the plugin

The agents this skill names are `trysm-auditor`, `trysm-builder`, `trysm-reviewer`, `trysm-sweeper`, `trysm-verifier` here. Launch those, not another agent of the same role.
