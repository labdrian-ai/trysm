---
name: codex-setup
description: Install, update or remove the trysm agents and command rules in the Codex home, which a plugin of Codex cannot carry. Use it when the user asks for that, when a delivery is denied for lack of the command rules, and after an update of the plugin.
license: MIT
metadata:
  author: labdrian-ai
  version: "1.0"
---

`<plugin>` stands for the folder of the trysm plugin, two folders above the folder of this SKILL.md, whose path Codex gives; write that absolute path in its place in commands.

## When to use

- The user asks to set up, update or remove what trysm adds to Codex.
- A hook denied a delivery and named this skill.
- The plugin was updated: run it after each update of the plugin, since nothing else tells that the installed files are old.

## Rules

- The script does the writing. Never write, edit or delete those files by hand, not even one the script left alone.
- Write nothing before the user's yes in text to the files you listed. A request to install, update or remove is not that yes: it comes before they saw the list.

## Steps

1. Run `sh "<plugin>/scripts/codex-setup.sh" status` and show its whole output. It writes nothing. Each line says what `install` and `remove` do with a file; both leave one whose line says `left`.
2. Say what was asked would do, and in which Codex home, ask for a yes, and end your reply there.
   - For an install or an update, list the files a line says `install` writes, updates, removes or records: a file that is not recorded counts, since `install` records it. With none, say so and stop.
   - For a removal, list the files a line says `remove deletes`, and those it says `remove leaves`: to delete these too, run `install` before `remove`, with a yes to both. With neither, say so and stop.
3. After the yes, run one of these, asking Codex to run it outside the sandbox, where the Codex home can be written: set `sandbox_permissions: "require_escalated"` and a `justification` that says what it writes or deletes and where.
   - Install or update: `sh "<plugin>/scripts/codex-setup.sh" install`
   - Removal: `sh "<plugin>/scripts/codex-setup.sh" remove`
4. If the user refuses the approval, stop. If Codex cannot ask (the call is rejected, as under the approval policy `never`), give the user the command of what was asked, to run in a terminal, with the absolute paths and the Codex home of the status:
   - Install or update: `CODEX_HOME="<Codex home>" sh "<plugin>/scripts/codex-setup.sh" install`
   - Removal: `CODEX_HOME="<Codex home>" sh "<plugin>/scripts/codex-setup.sh" remove`
5. Report what the script printed. A line that starts with `left` names a file it did not touch: the user may move it away and run this skill again. A line that starts with `failed` names one it could not write or delete.
6. After an install that wrote, say that a new session is needed: Codex reads agents and command rules only as a session starts.

## Removal

Run `remove` before the plugin is uninstalled, since the script goes with the plugin. With the rules removed and the plugin still installed, its hook denies each delivery, in a session started after the removal.
