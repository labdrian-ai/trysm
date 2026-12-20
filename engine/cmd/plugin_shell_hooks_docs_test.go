package main

// What the hooks of the playbook layer of the plugin do, as docs/reference.md says it (trysm-standalone-2).

import (
	"strings"
	"testing"
)

func TestTheDocsSayWhatThePlaybookLayersHooksDo(t *testing.T) {
	reference := flatText(readRepositoryFile(t, "docs/reference.md"))
	for _, sentence := range []string{
		"The hooks of the playbook layer, copied with its shell from andresfrei/playbook v5.11.5 (trysm-standalone-2), run no engine either: each is a script of `hooks/` that `sh` runs.",
		"`session-start.sh` and `adopt.sh` (SessionStart) print the rules and the README of the project's wiki, and recommend `/trysm:audit` while the project has no wiki or no audit.",
		"`ask.sh` (PreToolUse, Bash, 13 filters:",
		"asks before a delivery and blocks the call when it fails.",
		"`commit-check.sh` (PreToolUse, Bash, `git commit*` and `git * commit*`) denies a commit when the check of the wiki fails.",
		"`capture.sh` (PostToolUse, AskUserQuestion) appends each answered dialog to `dialogs.jsonl` in the plugin's data folder, on every install, after a best-effort filter (`scripts/redact.sed`) covers what looks like a secret; the variable `PLAYBOOK_CAPTURE=off`, set in the `env` key of a settings file, stops it.",
		"The wiki folder is the one `scripts/wiki-dir.sh` names: `docs/playbook/` where a project holds it, `docs/trysm/` otherwise (trysm-standalone-3, -4, -9).",
		"The skills of the playbook layer, copied from the same release, are `define`, `close`, `audit`, `audit-learning`, `permissions`, `presets`, `release`, `suggest` and `update`, with the agent `auditor` that `audit` launches (trysm-standalone-2): the first four and `suggest` keep their rules in `SKILL.md` and their steps in `references/steps.md`, so that the body stays within the lint budget and the lint baseline does not grow (trysm-standalone-14); `audit` also keeps the steps of its first run in `references/first-run.md`.",
		"They read the wiki folder with `scripts/wiki-dir.sh`, and spell no name of playbook but the credit line of each `SKILL.md` and of `agents/auditor.md`.",
		"`update` updates `trysm@<marketplace>`, and `suggest` sends its issue to the repository that the field `repository` of `plugin.json` names, with the issue forms `suggest-bug.yml` and `suggest-idea.yml` of `.github/ISSUE_TEMPLATE/` (trysm-standalone-19).",
		"`permissions` and `presets` keep a preset in `presets/NAME/` of the folder that `scripts/presets.sh base` prints: `$PLAYBOOK_HOME` when it is set, else `~/.claude/playbook` where it exists, else `~/.claude/trysm` (trysm-standalone-18).",
		"The options `language`, `clean_sessions` and `builder_questions`, declared as `userConfig` in plugin.json, reach `session-start.sh` as `CLAUDE_PLUGIN_OPTION_<KEY>`; the variables `PLAYBOOK_DRIVEN_BY` and `PLAYBOOK_CAPTURE` keep their names. The manifest declares `engines.claude-code` `>=2.1.337`, the floor of the hook fields (`if`, `onFailure`) and the `userConfig` options these hooks use.",
	} {
		if !strings.Contains(reference, sentence) {
			t.Errorf("docs/reference.md does not say: %s", sentence)
		}
	}
}
