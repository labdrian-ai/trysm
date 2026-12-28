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
		"Its texts are still those of the Claude Code plugin.",
		"Its manifest is `.codex-plugin/plugin.json`, written by hand like that of the other plugin, and names two hooks files that the generator writes: `hooks/shell.json`, for the hooks that run a shell script or print a file, and `hooks/engine.json`, for those that run the engine.",
		"It leaves out the agents, the output style, the skills `permissions` and `update`, `skills/_shared/SKILL.md`, the hooks on `Skill`, `Read` and `AskUserQuestion`, and `hooks/capture.sh`; a hook has no `if` and no `onFailure`, and a script is one entry.",
		"Its `hooks/fetch-engine.sh` reads `.codex-plugin/engine.release`.",
		"No marketplace file names it yet, so nobody can install it.",
		"A release writes nothing in it yet.",
	} {
		if !strings.Contains(reference, sentence) {
			t.Errorf("docs/reference.md does not say: %s", sentence)
		}
	}
}
