package plugingen_test

// The plugin for Codex CLI, plugins/trysm-codex/, generated from the sources of the Claude Code one
// (trysm-codex-10).

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/brand"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/overlaytest"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/plugingen"
)

func codexPlanned(t *testing.T) map[string]plugingen.File {
	t.Helper()
	files, err := plugingen.CodexFiles(overlaytest.RepoRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]plugingen.File{}
	for _, f := range files {
		out[f.Path] = f
	}
	return out
}

// The folder holds what the Claude Code one holds, but what Codex has no place for; a file the table of texts
// does not touch is byte for byte that of the other.
func TestTheCodexPluginHoldsTheFilesOfTheClaudePluginButThoseCodexCannotUse(t *testing.T) {
	claude, codex := planned(t), codexPlanned(t)
	leftOut := func(path string) bool {
		for _, prefix := range []string{"agents/", "output-styles/", "skills/permissions/", "skills/presets/", "skills/update/"} {
			if strings.HasPrefix(path, prefix) {
				return true
			}
		}
		return slices.Contains([]string{"skills/_shared/SKILL.md", "hooks/hooks.json", "hooks/capture.sh",
			"scripts/dialog-table.sh", "scripts/import-dialogs.sh", "scripts/presets.sh", "scripts/redact.sed",
			"scripts/settings-write.sh", "scripts/startup-context.sh"}, path)
	}
	var want, have []string
	for path := range claude {
		if !leftOut(path) {
			want = append(want, path)
		}
	}
	want = append(want, "hooks/engine.json", "hooks/shell.json",
		"skills/role-chain/agents/openai.yaml", "skills/sweeper/agents/openai.yaml")
	for path := range codex {
		have = append(have, path)
	}
	slices.Sort(want)
	slices.Sort(have)
	if !slices.Equal(have, want) {
		t.Fatalf("the plugin for Codex holds\n%v\nwant\n%v", have, want)
	}
	if _, ok := codex["skills/_shared/minimalism-contract.md"]; !ok {
		t.Error("the other files of _shared are gone")
	}
	// What the table does not name or change is byte for byte that of the other (U2b review e29cea2864c1-3/F2).
	// The download of the engine has a test of its own.
	passages, words := plugingen.CodexTable()
	keys := regexp.MustCompile(`(?m)^(?:disable-model-invocation|argument-hint|background):.*\n`)
	note := regexp.MustCompile("\n`<plugin>` stands for [^\n]*\n")
	same := map[string]bool{}
	for path, f := range codex {
		of, shared := claude[path]
		// A word limited to one file says nothing of the others.
		changed := func(w plugingen.CodexWord) bool {
			return (w.Path == "" || w.Path == path) && strings.Contains(string(of.Content), w.Old)
		}
		if !shared || path == "hooks/fetch-engine.sh" || path == "hooks/session-start.sh" || passages[path] ||
			(path == "rules.md" || strings.HasPrefix(path, "skills/")) && slices.ContainsFunc(words, changed) {
			continue
		}
		got, want := string(f.Content), string(of.Content)
		if strings.HasSuffix(path, "/SKILL.md") {
			got, want = note.ReplaceAllString(got, ""), keys.ReplaceAllString(want, "")
		}
		if got != want {
			t.Errorf("%s differs from the one of the Claude Code plugin", path)
		}
		same[path] = true
	}
	for _, path := range []string{"LICENSE", "scripts/wiki-dir.sh", "skills/go-testing/SKILL.md",
		"skills/_shared/actuals-record.schema.json", "skills/_shared/entry-contract.schema.json"} {
		if !same[path] {
			t.Errorf("%s was not compared", path)
		}
	}
	for path, f := range codex {
		if of, shared := claude[path]; shared && f.Executable != of.Executable {
			t.Errorf("%s: executable %v, want %v", path, f.Executable, of.Executable)
		}
	}
}

// The download of the engine reads the release file beside the manifest of its own plugin, says its failures
// where Codex shows them, and is otherwise that of the Claude Code plugin.
func TestTheCodexDownloadReadsTheReleaseFileOfItsManifest(t *testing.T) {
	const script = "hooks/fetch-engine.sh"
	got, claude := codexPlanned(t)[script], planned(t)[script]
	if !strings.Contains(string(got.Content), "release=${CLAUDE_PLUGIN_ROOT:?}/.codex-plugin/engine.release\n") {
		t.Errorf("%s does not read .codex-plugin/engine.release", script)
	}
	// But for the function that says a failure, with the comment above it.
	failure := regexp.MustCompile(`(?ms)^# [^\n]*\n(?:# [^\n]*\n)*fail\(\) \{\n.*?^\}\n`)
	cut := func(s string) string {
		if n := len(failure.FindAllString(s, -1)); n != 1 {
			t.Errorf("%s: %d functions fail", script, n)
		}
		return failure.ReplaceAllString(s, "")
	}
	want := strings.ReplaceAll(string(claude.Content), ".claude-plugin/", ".codex-plugin/")
	if cut(string(got.Content)) != cut(want) || !got.Executable {
		t.Errorf("%s differs in more than the folder of the release file and the failure, or is no program (%v)", script, got.Executable)
	}
}

// The manifest is written by hand: it names the two hooks files the generator writes, says that the plugin is
// experimental, and leaves the version to the release.
func TestTheCodexManifestNamesTheHooksFilesAndSaysItIsExperimental(t *testing.T) {
	read := func(rel string) map[string]any {
		data, err := os.ReadFile(filepath.Join(overlaytest.RepoRoot(t), filepath.FromSlash(rel)))
		if err != nil {
			t.Fatal(err)
		}
		var out map[string]any
		if err := json.Unmarshal(data, &out); err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		return out
	}
	got := read(plugingen.CodexDir + "/.codex-plugin/plugin.json")
	claude := read(plugingen.Dir + "/.claude-plugin/plugin.json")

	if got["name"] != brand.Name {
		t.Errorf("name = %v, want %s", got["name"], brand.Name)
	}
	if description, _ := got["description"].(string); !strings.Contains(description, "Codex") || !strings.Contains(strings.ToLower(description), "experimental") {
		t.Errorf("description = %q, want it to say that the plugin is experimental in Codex", description)
	}
	for _, key := range []string{"author", "homepage", "repository", "license", "keywords"} {
		if claude[key] == nil || !reflect.DeepEqual(got[key], claude[key]) {
			t.Errorf("%s = %v, want %v", key, got[key], claude[key])
		}
	}
	if want := []any{"./hooks/shell.json", "./hooks/engine.json"}; !reflect.DeepEqual(got["hooks"], want) {
		t.Errorf("hooks = %v, want %v", got["hooks"], want)
	}
	for _, key := range []string{"version", "userConfig", "engines"} {
		if _, ok := got[key]; ok {
			t.Errorf("the manifest declares %q", key)
		}
	}
}

// Check and Generate cover both folders.
func TestCheckNamesWhatDiffersInEitherFolder(t *testing.T) {
	root, claude := repoWithAPlugin(t)
	codex := filepath.Join(root, filepath.FromSlash(plugingen.CodexDir))
	if err := plugingen.Generate(root); err != nil {
		t.Fatal(err)
	}
	if err := plugingen.Check(root); err != nil {
		t.Fatalf("Check after Generate: %v", err)
	}
	for _, plugin := range []string{claude, codex} {
		path := filepath.Join(plugin, "rules.md")
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		data[0] ^= 1
		write(t, path, string(data))
	}
	write(t, filepath.Join(codex, "skills", "_shared", "SKILL.md"), "a skill Codex must not list")

	err := plugingen.Check(root)
	if err == nil {
		t.Fatal("Check passes over plugins that differ")
	}
	for _, want := range []string{
		plugingen.Dir + "/rules.md: differs",
		plugingen.CodexDir + "/rules.md: differs",
		plugingen.CodexDir + "/skills/_shared/SKILL.md: is not part of the plugin",
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("Check does not say %s:\n%v", want, err)
		}
	}

	if err := plugingen.Generate(root); err != nil {
		t.Fatal(err)
	}
	if err := plugingen.Check(root); err != nil {
		t.Errorf("Check after generating again: %v", err)
	}
	if _, err := os.Stat(filepath.Join(codex, ".codex-plugin", "plugin.json")); err != nil {
		t.Errorf("the manifest is gone: %v", err)
	}
}

// Without the manifest of one folder neither is written.
func TestGenerateRefusesACodexFolderWithoutAManifest(t *testing.T) {
	root, claude := repoWithAPlugin(t)
	codex := filepath.Join(root, filepath.FromSlash(plugingen.CodexDir))
	if err := os.RemoveAll(filepath.Join(codex, ".codex-plugin")); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(codex, "mine.txt"), "keep me")
	write(t, filepath.Join(claude, "mine.txt"), "keep me too")

	err := plugingen.Generate(root)

	if err == nil || !strings.Contains(err.Error(), plugingen.CodexDir+" has no manifest") {
		t.Errorf("Generate = %v, want a refusal that names %s", err, plugingen.CodexDir)
	}
	for _, plugin := range []string{claude, codex} {
		if _, err := os.Stat(filepath.Join(plugin, "mine.txt")); err != nil {
			t.Errorf("a file was removed: %v", err)
		}
	}
}
