---
name: close
description: Close a work when it is built, or a unit of it. Checks the build against its spec, has the reviewer read a risky change, proposes one line for each repeated mistake or decision, sorts what the subagents learned, and updates the wiki's shared pages.
background: false
license: MIT
metadata:
  author: labdrian-ai
  version: "1.0"
---

<!-- Copied from andresfrei/playbook v5.11.5 (MIT) and changed by labdrian-ai; see NOTICE. -->

`<plugin>` stands for the folder of the trysm plugin, two folders above the folder of this SKILL.md, whose path Codex gives; write that absolute path in its place in commands.

## When to use

- The owner says a work, or a unit of it, is built and asks to close it, finish it, or check it before delivery.

Do not use it for a small change with no work: run its tests and commit.

## Rules

- Ask one question at a time, with a recommendation, then stop and wait. Ask it in text, in your reply, with its options numbered and the recommended one first; ask with no options a question that has none to offer. Start the question with its type, one of these words copied as they are in any language: Session, Accept, Delivery, Load, Record, Finding, Remote, Setup, Product, Technical, Design, Scope, Problem, Clarify; the question and its options stay in the owner's language. When a question asks the owner to approve or judge something they have not seen in this conversation, such as a file, an image, or a list of steps, put its full path or link, or its content, in the question.
- The wiki is a folder of the project, and `<wiki>` below stands for it: run `sh -c '. "<plugin>/scripts/wiki-dir.sh"; wiki_dir .'` from the project's root to read its path, and use that path wherever `<wiki>` appears.
- Do each light step without asking, and ask each medium one, by the weights of the rules (R18). A finding is fixed only when it affects correctness.
- Push, pull requests, merges, and releases are the owner's decisions.

## Steps

Read `references/steps.md` in full before the first step, and do its steps in order: they hold the whole procedure, and they launch the agent `reviewer` and run other skills of this plugin by name.

## Output

- The check's result, the reviewer's findings and what was fixed, the lines proposed and accepted, the pages changed, whether `audit-learning` ran, and the version recommended, or the works not released since the last tag when the project releases after several works together.

## Agent names in the plugin

The agents this skill names are `trysm-auditor`, `trysm-builder`, `trysm-reviewer`, `trysm-sweeper`, `trysm-verifier` here. Launch those, not another agent of the same role.
