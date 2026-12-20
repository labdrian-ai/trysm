---
name: update
description: Update the installed trysm: compares it with the latest release of its marketplace and, on the owner's yes, runs the marketplace and plugin update.
background: false
license: MIT
metadata:
  author: labdrian-ai
  version: "1.0"
---

<!-- Copied from andresfrei/playbook v5.11.5 (MIT) and changed by labdrian-ai; see NOTICE. -->

## When to use

- The owner runs `/trysm:update` or asks to update trysm, or says yes when `audit` offers it (agent-runs-skills-1). Never on your own.

## Rules

- It changes the user's level (the plugin installed on the machine), so it runs only on the owner's run of the skill or yes to the offer, which is the explicit request one-audit-5 asks for (install-update-3).
- Ask with `AskUserQuestion` when available, with the `header` word `Setup` copied as it is; the question and its options stay in the owner's language. Put the commands in the question.

## Steps

1. **Installed.** Run `claude plugin list --json` and take every object whose `id` starts with `trysm@`: its `version`, its `scope`, and the marketplace after the `@`. There may be more than one, one per scope or project; report each with its scope. With none, say trysm is not installed from a marketplace (a `--plugin-dir` copy is not listed) and stop.
2. **Latest.** For each marketplace, find its `source.repo` in `~/.claude/plugins/known_marketplaces.json` and run `gh release view --repo <repo> --json tagName`. Strip a leading `v` from the tag and compare it with the installed version as semver. When `gh` is missing, not signed in, or offline, or the marketplace has no GitHub `source.repo`, say the version could not be checked and stop.
3. **Up to date.** When no install is behind, say so with the versions and stop.
4. **Behind.** Show each install's version, scope, and the latest, and ask the owner whether to run, for each one behind: `claude plugin marketplace update <marketplace>`, then `claude plugin update trysm@<marketplace>`, adding `--scope <scope>` when the install's scope is not `user`. Recommended option first: yes.
5. **Run.** On the yes, run the two commands in that order and show their output. When one fails, show its message, stop, and do not retry.
6. **Reload.** Recommend `/reload-plugins` in open sessions to apply the new version; without it, the version loads on the next launch of Claude Code.

## Output

- The installed versions with their scope, the latest release, whether each is behind, the commands run and their result, and the recommendation to run `/reload-plugins`; or why the version could not be checked.
