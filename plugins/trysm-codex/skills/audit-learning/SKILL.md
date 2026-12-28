---
name: audit-learning
description: Find what repeats across the project's works, such as the same answer or correction, and propose a delegation, a rule, a skill, or an agent. On the owner's request, or offered by close at the end of a work.
background: false
license: MIT
metadata:
  author: labdrian-ai
  version: "1.0"
---

<!-- Copied from andresfrei/playbook v5.11.5 (MIT) and changed by labdrian-ai; see NOTICE. -->

`<plugin>` stands for the folder of the trysm plugin, two folders above the folder of this SKILL.md, whose path Codex gives; write that absolute path in its place in commands.

## When to use

- The owner runs `$trysm:audit-learning` or asks for it, or says yes when `close` offers it after a whole work closes (cross-work-learning-4).

## Rules

- Propose; the owner decides. Write no piece, rule, or delegation without the owner's yes: a new piece is medium (R18).
- Keep no record of its own: no list of candidates, levels, or counts. What was learned from the works is the line `Learned: <date>` in each work's `spec.md` (cross-work-learning-3).
- A repetition in the works is the same thing in two different works; once is not enough (cross-work-learning-5).
- A line of `AGENTS.md` that did not hold is not answered with another line (rule-promotion-4): no new or reworded line of text for it, never an `allow` rule, never a hook for the project, and never the skill `suggest` (user-suggestions-1, rule-promotion-3). Step 3 says what to record instead, by what the line covers.
- Ask one question at a time, with a recommendation, then stop and wait. Ask it in text, in your reply, with its options numbered and the recommended one first; ask with no options a question that has none to offer. Start the question with its type, one of these words copied as they are in any language: Session, Accept, Delivery, Load, Record, Finding, Remote, Setup, Product, Technical, Design, Scope, Problem, Clarify; the question and its options stay in the owner's language. When a question asks the owner to approve or judge something they have not seen in this conversation, such as a file, an image, or a list of steps, put its full path or link, or its content, in the question.
- The wiki is a folder of the project, and `<wiki>` below stands for it: run `sh -c '. "<plugin>/scripts/wiki-dir.sh"; wiki_dir .'` from the project's root to read its path, and use that path wherever `<wiki>` appears.

## Steps

Read `references/steps.md` in full before the first step, and do its steps in order: they hold the whole procedure.

## Output

- The works read, each repetition with its IDs, the owner's answer, what was written and in which file, and the works marked `Learned:`.
- The lines that did not hold: the line, its file and date, the two decisions and their dates, the cause, the owner's answer, and the decision recorded.
- The lines skipped for having no date, each with its file.
