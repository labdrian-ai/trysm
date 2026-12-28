package plugingen

// The plugin for Codex CLI, plugins/trysm-codex/ (trysm-codex-10): the files of the Claude Code plugin less
// those Codex has no use for, with hooks files and a manifest of its own. The texts are those of the Claude
// Code plugin with the table of codex_texts.go applied.

import (
	"bytes"
	_ "embed"
	"slices"
	"strings"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/settings"
)

// CodexDir is the root of the plugin for Codex, relative to the repository.
const CodexDir = Dir + "-codex"

// codexManifestDir is the folder of that plugin that is written by hand.
const codexManifestDir = ".codex-plugin"

// codexLeftOut are the files and, with a trailing slash, the folders of the Claude Code plugin that the one
// for Codex does not hold: a plugin of Codex cannot carry agents and has no output style; permissions, presets
// and update only handle what is Claude Code's (trysm-codex-11); Codex lists _shared/SKILL.md as a skill;
// capture.sh runs on a tool Codex has not; and the scripts served only what is cut. The hooks files are its own.
var codexLeftOut = []string{
	"agents/", "output-styles/", "skills/permissions/", "skills/presets/", "skills/update/",
	"skills/_shared/SKILL.md", "hooks/capture.sh", claudeHooksFile,
	"scripts/dialog-table.sh", "scripts/import-dialogs.sh", "scripts/presets.sh", "scripts/redact.sed",
	"scripts/settings-write.sh", "scripts/startup-context.sh",
}

// CodexRuleForms are the words a command rule of the plugin for Codex starts with: the hook that denies a
// delivery lets a plain command through only when each delivery in it starts with one of them
// (trysm-codex-15), and the setup writes its rules from this list.
var CodexRuleForms = [][]string{
	{"git", "push"}, {"gh", "pr", "create"}, {"gh", "pr", "merge"}, {"gh", "release", "create"},
	{"gh", "release", "edit"}, {"gh", "release", "delete"}, {"gh", "release", "delete-asset"},
	{"gh", "release", "upload"},
}

// codexSessionStartPath is the script of the session start, which the plugin for Codex has of its own
// (trysm-codex-14): Codex has no options of a plugin and no driven session.
const codexSessionStartPath = "hooks/session-start.sh"

//go:embed codex-session-start.sh
var codexSessionStart []byte

// CodexFiles are the files the generator writes for the plugin for Codex, in the order of their paths.
func CodexFiles(repoRoot string) ([]File, error) {
	claude, err := Files(repoRoot)
	if err != nil {
		return nil, err
	}
	shell, engine, err := settings.CodexPluginHooks()
	if err != nil {
		return nil, err
	}
	files := []File{{Path: "hooks/shell.json", Content: shell}, {Path: "hooks/engine.json", Content: engine}}
	for _, f := range claude {
		if slices.ContainsFunc(codexLeftOut, func(out string) bool {
			return f.Path == out || strings.HasSuffix(out, "/") && strings.HasPrefix(f.Path, out)
		}) {
			continue
		}
		if f.Path == codexSessionStartPath {
			f.Content = codexSessionStart
		}
		if f.Path == settings.PluginDownloadScript {
			// The release file is beside the manifest of the plugin that is installed.
			f.Content = bytes.ReplaceAll(f.Content, []byte(manifestDir+"/"), []byte(codexManifestDir+"/"))
		}
		files = append(files, f)
	}
	slices.SortFunc(files, byPath)
	if err := codexTexts(files); err != nil {
		return nil, err
	}
	policies, err := codexFrontMatter(files)
	if err != nil {
		return nil, err
	}
	files = append(files, policies...)
	slices.SortFunc(files, byPath)
	return files, nil
}
