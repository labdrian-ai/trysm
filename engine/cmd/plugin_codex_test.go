package main

// plugin-generate covers the plugin for Codex CLI too, and docs/reference.md says so (trysm-codex-10).

import (
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/overlaytest"
)

func TestPluginGenerateCheckNamesBothPlugins(t *testing.T) {
	p := newCapturedProcess()
	d := testDeps()
	d.getenv = environmentOf(map[string]string{"OVERLAY_DIR": overlaytest.RepoRoot(t)})

	run(p.process, d, []string{"plugin-generate", "--check"})

	const want = "plugin-generate: OK (plugins/trysm and plugins/trysm-codex match their sources)\n"
	if len(p.exits) != 0 || p.err.Len() != 0 || p.out.String() != want {
		t.Errorf("exits %v, stdout %q, stderr %q, want stdout %q", p.exits, p.out.String(), p.err.String(), want)
	}
}

func TestTheDocsSayWhatPluginGenerateWritesForCodex(t *testing.T) {
	reference := flatText(readRepositoryFile(t, "docs/reference.md"))
	for _, sentence := range []string{
		"It also writes plugins/trysm-codex/, the plugin for Codex CLI, which is experimental, from the same sources; --check covers both folders.",
		"Its texts are those of the Claude Code plugin with one table applied, `engine/plugingen/codex_texts.go`: what is of Claude Code is replaced or cut, and the generator fails when a text of the table is not where the table says.",
		"It also fails when the end of a file that the table cuts is not the one that was cut.",
		"Of the front matter of a skill it keeps `name`, `description`, `license` and `metadata`; a skill with `disable-model-invocation: true` gets `agents/openai.yaml`, so that Codex does not invoke it on its own.",
		"It fails too on a front matter that is not closed, holds a blank line or a comment, or gives that key another value than `true` or `false`, and on a skill with an `agents/openai.yaml` of its own.",
		"`audit` keeps the wiki part and the first run, and `audit-learning` the reading of the works.",
		"Its manifest is `.codex-plugin/plugin.json`, written by hand like that of the other plugin, and names two hooks files that the generator writes: `hooks/shell.json`, for the hooks that run a shell script or print a file, and `hooks/engine.json`, for those that run the engine.",
		"It leaves out the agents, the output style, the skills `permissions`, `presets` and `update`, `skills/_shared/SKILL.md`, the hooks on `Skill`, `Read` and `AskUserQuestion`, `hooks/capture.sh`, and the scripts that served only what is cut (`presets.sh`, `settings-write.sh`, `startup-context.sh`, `import-dialogs.sh`, `dialog-table.sh` and `redact.sed`); a hook has no `if` and no `onFailure`, and a script is one entry.",
		"Its `hooks/fetch-engine.sh` reads `.codex-plugin/engine.release`.",
		"No marketplace file names it yet, so nobody can install it.",
		"A release writes nothing in it yet.",
		// The session start (trysm-codex-12, -14).
		"Its `hooks/session-start.sh` is a script of its own, `engine/plugingen/codex-session-start.sh`: it prints the rules, the folder of the plugin, which the skills write as `<plugin>`, and the README of the project's wiki, with no language question, no option and no driven session.",
		"The build mode is the line `Build mode: main` or `Build mode: builder` in the `AGENTS.md` at the root of the repository, else in `${CODEX_HOME:-$HOME/.codex}/AGENTS.md`, and `main` with no line; the hook that names the builder reads it with the same script.",
		"The hook that asks first looks for its line in the file Codex loads for the user: `AGENTS.override.md` of that folder when it holds more than white space, else `AGENTS.md`.",
		"A README of up to 9,000 bytes is printed, and a longer one is named to be read first; the hook sets `additionalContextLimit` to 8000 tokens, since Codex keeps 2,500 by default.",
		"It records in `${CLAUDE_PLUGIN_DATA}/command-rules/<session_id>` one line, `present` or `absent`: whether `${CODEX_HOME:-$HOME/.codex}/rules/trysm.rules` was there, a file that is not empty.",
		"It writes it on `startup`, `resume`, `clear` and `fork`, never on `compact`, only for a `session_id` of letters, digits and hyphens, and removes records older than 30 days; a reader takes no record, and anything but `present`, as absent.",
		// The denial of a delivery (trysm-codex-15).
		"Its `hooks/ask.sh` cannot ask, since a hook of Codex cannot: it is that of the other plugin, with what it does with a delivery from `engine/plugingen/codex-ask.sh`, and it says nothing of a command that does not deliver.",
		"A command that delivers, or that it cannot read, it denies, but when the record says `present`, `permission_mode` is `default`, the command is plain, and each delivery in it starts with the words of a command rule.",
		"An argument that is empty and made of several quoted parts is not plain either.",
		"For a `gh api` call the reason says also that the person runs it when no `gh pr` or `gh release` command does the same.",
		"A rules file that does not parse makes Codex drop the user's rules and only warn, while the record says `present`, so the hook says nothing of a plain delivery that then asks nobody.",
		"A `prompt` rule asks the reviewer the user configured, who may not be the person.",
		"A plain command is made of simple commands of literal words, quoted or not, joined by `&&`, `||`, `;`, a pipe or a new line, with no redirection, variable, substitution, glob, backslash, assignment, comment, reserved word or lone `&`.",
		"The words of the command rules are `git push`, `gh pr create`, `gh pr merge` and `gh release create`, `edit`, `delete`, `delete-asset` or `upload`, listed in `CodexRuleForms`; a `gh api` call that delivers is always denied.",
		"The reason of the denial says the first of these that holds: there is no record `present`, so install the rules with the skill `codex-setup`, which is not shipped yet, or start a new session; the approval policy is `never`, so the person runs the command; or the command is not plain.",
		"A hook of Codex that ends with a status other than 0 or 2 lets the call go on, so the command in `hooks/shell.json` ends with 2, which blocks, when the script fails, and the script does so when it cannot read its input, such as with no `awk`.",
		"Known limits: text written to a shell that is already open reaches no hook, and Codex compares no rule for a shell other than sh, bash or zsh.",
		"A download that fails is said in the `systemMessage` of the hook, which ends well, since of a hook that fails Codex shows only `hook exited with code N` and drops what the hook wrote.",
	} {
		if !strings.Contains(reference, sentence) {
			t.Errorf("docs/reference.md does not say: %s", sentence)
		}
	}
}
