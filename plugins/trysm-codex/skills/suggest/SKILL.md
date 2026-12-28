---
name: suggest
description: Send a well-founded suggestion or bug about trysm to the plugin's repository as a GitHub issue, when the user asks for it with $trysm:suggest or in their words.
background: false
license: MIT
metadata:
  author: labdrian-ai
  version: "1.0"
---

<!-- Copied from andresfrei/playbook v5.11.5 (MIT) and changed by labdrian-ai; see NOTICE. -->

`<plugin>` stands for the folder of the trysm plugin, two folders above the folder of this SKILL.md, whose path Codex gives; write that absolute path in its place in commands.

## When to use

- The user runs `$trysm:suggest` or asks, in their words, to send a suggestion or report a bug about trysm. Never on your own: `close` and `audit-learning` do not offer it (user-suggestions-1).

## Rules

- Send only a suggestion that meets six rules (user-suggestions-6). Take what the conversation already says, ask for what is missing, and send nothing without it:
  1. What happened: the concrete case.
  2. The piece of trysm it is about, a rule, skill, hook, or agent, quoted.
  3. Why it is a problem: what it cost.
  4. What it proposes and what that solves.
  5. It holds for any project. When it holds only for the user's, do not send it; propose a line for the user's own `AGENTS.md` instead (R16).
  6. One subject per issue.
- Nothing of the user's project goes in the text: no code, paths, names, or data (user-suggestions-1). This wins over an exact error text: replace the project's paths and names in it with placeholders such as `<project>/<file>`.
- The issue is in English, and it is shown with a translation into the user's language before the yes (user-suggestions-3).
- Sending is heavy (R18): nothing is sent without the user's yes to the full text. Never answer the send yourself: a driven session sends that question to the session that drives it (driven-self-answer-1). Pass no label (user-suggestions-7).
- Ask in text, one question at a time, starting with the type word `Clarify` (copied as it is, no recommended option) for a missing fact and `Delivery` for the send; the question and its options stay in the user's language.

## Steps

Read `references/steps.md` in full before the first step, and do its steps in order: they hold the whole procedure.

## Output

- The link of the issue or comment; or the prefilled link and the body to paste; or why nothing was sent: a rule not met, the user's no, or a `repository` field missing or not on GitHub.
