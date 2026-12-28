---
name: define
description: Define a change with the owner before code, such as a feature, a new technology, or a new project. Names the type of change, interviews the owner until the spec can be written, and records each decision in their words.
background: false
license: MIT
metadata:
  author: labdrian-ai
  version: "1.0"
---

<!-- Copied from andresfrei/playbook v5.11.5 (MIT) and changed by labdrian-ai; see NOTICE. -->

`<plugin>` stands for the folder of the trysm plugin, two folders above the folder of this SKILL.md, whose path Codex gives; write that absolute path in its place in commands.

## When to use

- The owner asks for a change larger than a small one: a feature, a new technology, or a new project.
- The owner asks to define, specify, or plan a change before it is built.

Do not use it for a small change, one that could be finished from the request and the diff alone: do it directly.

## Rules

- Ask one question at a time, with a recommendation, then stop and wait. Ask it in text, in your reply, with its options numbered and the recommended one first; ask with no options a question that has none to offer. Start the question with its type, one of these words copied as they are in any language: Session, Accept, Delivery, Load, Record, Finding, Remote, Setup, Product, Technical, Design, Scope, Problem, Clarify; the question and its options stay in the owner's language. When a question asks the owner to approve or judge something they have not seen in this conversation, such as a file, an image, or a list of steps, put its full path or link, or its content, in the question.
- The wiki is a folder of the project, and `<wiki>` below stands for it: run `sh -c '. "<plugin>/scripts/wiki-dir.sh"; wiki_dir .'` from the project's root to read its path, and use that path wherever `<wiki>` appears.
- Only the owner decides. Before each question, search `<wiki>/works/*/decisions.md`, and a memory search tool, such as `mem_search`, when one is loaded; when a decision already answers it, cite it instead of asking.
- Record an answer as a decision only when the owner chose between real options or set a limit you could not infer, the code does not say it, and someone would ask why in six months. Going ahead with a step is not a decision.
- Write only what the code does not say: what, why, the decisions, and how to check it. Do not describe files or architecture that the agent can read.
- No code, scaffold, or dependency until the owner accepts the spec.

## Steps

Read `references/steps.md` in full before the first step, and do its steps in order: they hold the whole procedure, and they launch the agent `reviewer` and run other skills of this plugin by name.

## Gotchas

- A decision row has five columns: `| ID | Date | Decision | Who decided | Their words |`. IDs are `<work>-<n>`. "Their words" holds the owner's own text, or the option they chose, quoted.
- An answer that differs from an earlier decision replaces it: start the new decision with "Replaces <ID>." and leave the earlier row as it is; `close` marks it when it moves the shared pages to the new decision.
- An answer the owner already gave in an earlier decision is a rule waiting to be written: propose the line, or the delegation in the project's `AGENTS.md`, citing both decisions.

## Output

- The type of change, the work's folder, the reviewer's findings and what was fixed when it ran, and the spec accepted, or the one question waiting for the owner.

## Agent names in the plugin

The agents this skill names are `trysm-auditor`, `trysm-builder`, `trysm-reviewer`, `trysm-sweeper`, `trysm-verifier` here. Launch those, not another agent of the same role.
