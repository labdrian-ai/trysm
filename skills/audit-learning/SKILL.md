---
name: audit-learning
description: Find what repeats across the project's works and in the dialogs the owner answered, such as the same answer or correction, and propose a delegation, a rule, a skill, or an agent. On the owner's request, or offered by close at the end of a work.
background: false
license: MIT
metadata:
  author: labdrian-ai
  version: "1.0"
---

<!-- Copied from andresfrei/playbook v5.11.5 (MIT) and changed by labdrian-ai; see NOTICE. -->

## When to use

- The owner runs `/trysm:audit-learning` or asks for it, or says yes when `close` offers it after a whole work closes (cross-work-learning-4).

## Rules

- Propose; the owner decides. Write no piece, rule, or delegation without the owner's yes: a new piece is medium (R18).
- Keep no record of its own: no list of candidates, levels, or counts. What was learned from the works is the line `Learned: <date>` in each work's `spec.md` (cross-work-learning-3). The answered dialogs are the capture hook's file in the plugin's data folder, not the skill's: the skill writes nothing into it except through the import (dialog-learning-2).
- A repetition in the works is the same thing in two different works; once is not enough (cross-work-learning-5). This does not apply to the dialogs, which repeat inside one work and across projects (dialog-learning-6).
- A line of `CLAUDE.md` or `.claude/rules/` that did not hold is not answered with another line (rule-promotion-4): no new or reworded line of text for it, never an `allow` rule, never a hook for the project, and never the skill `suggest` (user-suggestions-1, rule-promotion-3). Step 3 and step 10 say what to propose instead, by what the line covers; a permission rule is written only on the owner's yes, with the exact rule shown in the question.
- The lines of the dialogs hold the text of questions and answers of every project: they stay on the machine, and no step copies them into a repository (dialog-learning-6).
- Ask one question at a time, with a recommendation, then stop and wait. Ask it with `AskUserQuestion` when available, one question per dialog, recommended option first; ask in text a question that has no options to offer. Its `header` is the question's type, one of these words copied as they are in any language: Session, Accept, Delivery, Load, Record, Finding, Remote, Setup, Product, Technical, Design, Scope, Problem, Clarify; the question and its options stay in the owner's language. When a question asks the owner to approve or judge something they have not seen in this conversation, such as a file, an image, or a list of steps, put its full path or link, or its content, in the question.
- The wiki is a folder of the project, and `<wiki>` below stands for it: run `sh -c '. "${CLAUDE_PLUGIN_ROOT}/scripts/wiki-dir.sh"; wiki_dir .'` from the project's root to read its path, and use that path wherever `<wiki>` appears.

## Steps

Read `references/steps.md` in full before the first step, and do its steps in order: they hold the whole procedure.

## Output

- The works read, each repetition with its IDs, the owner's answer, what was written and in which file, and the works marked `Learned:`.
- The table of the answered dialogs shown, and each proposal from them with the owner's answer and what was written.
- The lines that did not hold, from the works and from the dialogs: the line, its file and date, the counts (the two decisions and their dates, or the questions by project with the first and last day), the cause, the owner's answer, and what was written (a permission rule and its file, or only a decision).
- The lines skipped for having no date, each with its file.
