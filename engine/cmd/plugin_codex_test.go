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
	} {
		if !strings.Contains(reference, sentence) {
			t.Errorf("docs/reference.md does not say: %s", sentence)
		}
	}
}
