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
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/workspec"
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
		"skills/role-chain/agents/openai.yaml", "skills/sweeper/agents/openai.yaml",
		"setup/rules/trysm.rules", "scripts/codex-setup.sh", "skills/codex-setup/SKILL.md")
	for _, agent := range plugingen.Agents {
		want = append(want, agentFile(agent))
	}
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

// What the skill codex-setup is to install in Codex: the agents and the command rules (trysm-codex-21).

func agentFile(name string) string { return "setup/agents/trysm-" + name + ".toml" }

// tomlText undoes what the generator writes in a TOML string.
var tomlText = strings.NewReplacer(`\\`, `\`, `\"`, `"`)

// instructions are the developer_instructions of an agent file of the plugin for Codex.
func instructions(t *testing.T, files map[string]plugingen.File, name string) string {
	t.Helper()
	text := string(files[agentFile(name)].Content)
	_, rest, ok := strings.Cut(text, "\ndeveloper_instructions = \"\"\"\n")
	body, after, closed := strings.Cut(rest, "\"\"\"\n")
	if !ok || !closed || after != "" {
		t.Fatalf("%s does not end with its developer_instructions:\n%s", agentFile(name), text)
	}
	return tomlText.Replace(body)
}

// An agent file holds the four keys Codex applies, and no key that would look like a limit it does not set.
func TestEachAgentOfTheSourcesIsWrittenAsAFileOfCodex(t *testing.T) {
	files, claude := codexPlanned(t), planned(t)
	efforts := 0
	for _, name := range plugingen.Agents {
		f, ok := files[agentFile(name)]
		if !ok {
			t.Errorf("no file %s", agentFile(name))
			continue
		}
		head, _, _ := strings.Cut(string(f.Content), "\ndeveloper_instructions = ")
		var keys []string
		for _, line := range strings.Split(head, "\n") {
			if key, _, ok := strings.Cut(line, " = "); ok && !strings.HasPrefix(line, "#") {
				keys = append(keys, key)
			}
		}
		want := []string{"name", "description"}
		source := string(claude["agents/"+name+".md"].Content)
		if m := regexp.MustCompile(`(?m)^effort: (\w+)$`).FindStringSubmatch(source); m != nil {
			efforts++
			want = append(want, "model_reasoning_effort")
			if line := `model_reasoning_effort = "` + m[1] + `"`; !strings.Contains(head, line) {
				t.Errorf("%s does not say %s", agentFile(name), line)
			}
		}
		if !slices.Equal(keys, want) || f.Executable {
			t.Errorf("%s: keys %v, executable %v, want %v", agentFile(name), keys, f.Executable, want)
		}
		if line := `name = "trysm-` + name + `"`; !strings.Contains(head, line+"\n") {
			t.Errorf("%s does not say %s", agentFile(name), line)
		}
		if body := instructions(t, files, name); !strings.Contains(body, "return envelope") && !strings.Contains(body, "Return findings only.") {
			t.Errorf("%s: the instructions are not those of the agent:\n%s", agentFile(name), body)
		}
	}
	if efforts == 0 || efforts == len(plugingen.Agents) {
		t.Fatalf("%d of the sources have an effort, want some and not all", efforts)
	}
}

// The attribution of the copied agent stays in its file, and is no instruction.
func TestTheCodexAuditorKeepsItsAttributionAsAComment(t *testing.T) {
	const credit = "# Copied from andresfrei/playbook v5.11.5 (MIT) and changed by labdrian-ai; see NOTICE.\n"
	files := codexPlanned(t)
	if text := string(files[agentFile("auditor")].Content); !strings.HasPrefix(text, credit) {
		t.Errorf("%s does not start with the attribution:\n%s", agentFile("auditor"), text)
	}
	if body := instructions(t, files, "auditor"); strings.Contains(body, "andresfrei") || strings.Contains(body, "<!--") {
		t.Errorf("the attribution is in the instructions:\n%s", body)
	}
}

// The texts of the agents say what holds in Codex.
func TestTheTextsOfTheCodexAgentsSayWhatHoldsInCodex(t *testing.T) {
	files := codexPlanned(t)
	stop := "Your brief needs exactly one line `" + workspec.SpecLine + "`: the path, which may be absolute, ends so, with `<wiki>` " +
		"`docs/playbook` or `docs/trysm`, the folder of the project's wiki, and more units may follow, each after `, `. Each " +
		"unit cited must be exactly one row of the `## Units` table of that spec. Otherwise do no work: change nothing and " +
		"return the envelope with status `blocked`, saying that the brief needs that line. A launch that fixes confirmed ledger " +
		"ids needs it too."
	for _, c := range []struct {
		name      string
		has, lack []string
	}{
		{"auditor", []string{"You explore the wiki for the audit. The brief gives the steps to follow", "Use it from the skill `audit`, to check the wiki against the code",
			"List the files with a command first, since the brief gives patterns such as `<wiki>/*.md` and not their paths, and give the command that reads only quoted paths that an earlier result listed, never a guessed one"},
			[]string{"setup", "the tools", "the number or the limit", "server", "Read tool"}},
		{"builder", []string{stop, "Before your first change, read the skill `$trysm:test-first` and follow it"}, nil},
		{"reviewer", []string{"Never edit or delegate, and run only commands that read.", "the project rules to check come in the brief.",
			`{"candidate":{"base":"<sha>","head":"<sha>","diff_sha256":"<hex>"}`},
			[]string{"Never edit, run, or delegate.", "since it does not read", "since you do not read"}},
		{"verifier", []string{"and the project rules its commands must follow)", `{"verdicts":[{"id":"F1"`, `{"checks":[{"command":`},
			[]string{"does not read"}},
	} {
		text := string(files[agentFile(c.name)].Content)
		body := tomlText.Replace(text)
		for _, want := range c.has {
			if !strings.Contains(body, want) {
				t.Errorf("%s does not say %q", c.name, want)
			}
		}
		for _, gone := range c.lack {
			if strings.Contains(body, gone) {
				t.Errorf("%s says %q", c.name, gone)
			}
		}
	}
	// The hook that names the builder asks for the same line.
	mode := string(files["hooks/builder-mode.md"].Content)
	for _, want := range []string{workspec.SpecLine, "that cites a row of the `## Units` table of that spec"} {
		if !strings.Contains(mode, want) {
			t.Errorf("hooks/builder-mode.md does not say %q, so the stop line of the builder no longer agrees with it", want)
		}
	}
}

// The reports the engine reads are those of the sources, byte for byte.
func TestTheReportsOfReviewerAndVerifierStayWordForWord(t *testing.T) {
	files, claude := codexPlanned(t), planned(t)
	for _, name := range []string{"reviewer", "verifier"} {
		body := instructions(t, files, name)
		found := 0
		for _, line := range strings.Split(string(claude["agents/"+name+".md"].Content), "\n") {
			if strings.HasPrefix(line, "This replaces the return envelope") || strings.HasPrefix(line, "For every finding id") ||
				strings.HasPrefix(line, "When the prompt asks for the report of an exemption") || strings.HasPrefix(line, "End with the return envelope") {
				found++
				if !strings.Contains(body, line+"\n") {
					t.Errorf("%s no longer holds the line %q", name, line)
				}
			}
		}
		if found < 2 {
			t.Fatalf("%s: %d lines of its report found in the source", name, found)
		}
	}
}

// Codex puts no bin/ of a plugin on the PATH, and a subagent does not get the text of SessionStart.
func TestEachCodexAgentThatRunsTheCommandSaysWhereItIs(t *testing.T) {
	const line = "`trysm` in a command is `<plugin>/bin/trysm`, where `<plugin>` is the folder of the trysm plugin, two folders " +
		"above the folder of any SKILL.md of a trysm skill, whose paths Codex lists to you; write that absolute path in its " +
		"place: Codex does not put it on the PATH."
	files := codexPlanned(t)
	for name, want := range map[string]int{"auditor": 0, "builder": 1, "reviewer": 0, "sweeper": 1, "verifier": 0} {
		if got := strings.Count(instructions(t, files, name), line); got != want {
			t.Errorf("%s says where the command is %d times, want %d", name, got, want)
		}
	}
}

// The rules are one prompt for each form the hook lets through, and nothing else.
func TestTheCodexRulesAskForExactlyTheFormsOfCodexRuleForms(t *testing.T) {
	text := string(codexPlanned(t)["setup/rules/trysm.rules"].Content)
	var got []string
	for _, m := range regexp.MustCompile(`(?m)^    pattern = \[(.*)\],$`).FindAllStringSubmatch(text, -1) {
		got = append(got, strings.ReplaceAll(strings.ReplaceAll(m[1], `"`, ""), ", ", " "))
	}
	var want []string
	for _, form := range plugingen.CodexRuleForms {
		want = append(want, strings.Join(form, " "))
	}
	if len(want) == 0 || !slices.Equal(got, want) {
		t.Fatalf("patterns = %v, want %v", got, want)
	}
	for part, count := range map[string]int{
		"prefix_rule(": len(want), `    decision = "prompt",`: len(want), "    justification = \"": len(want),
		"    match = [": len(want), "    not_match = [": len(want), "decision =": len(want),
	} {
		if n := strings.Count(text, part); n != count {
			t.Errorf("%q %d times, want %d", part, n, count)
		}
	}
}

// changedRepo is a repository whose agent name has the source that change makes of it.
func changedRepo(t *testing.T, name string, change func(string) string) string {
	t.Helper()
	root, _ := repoWithAPlugin(t)
	source := filepath.Join(root, "agents", name+".md")
	content, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	changed := change(string(content))
	if changed == string(content) {
		t.Fatalf("%s: nothing changed", source)
	}
	write(t, source, changed)
	return root
}

// front adds a line to the front matter.
func front(line string) func(string) string {
	return func(s string) string { return strings.Replace(s, "---\n", "---\n"+line+"\n", 1) }
}

func swap(old, new string) func(string) string {
	return func(s string) string { return strings.Replace(s, old, new, 1) }
}

// Whatever a source holds, the TOML string reads back as it: quotes, backslashes and control characters are
// escaped, and a line of the body keeps its end.
func TestACodexAgentFileEscapesWhatItsSourceHolds(t *testing.T) {
	root := changedRepo(t, "reviewer", func(s string) string {
		s = strings.Replace(s, "description: Reviewer role,", "description: Reviewer \"role\" \\ a\tb,", 1)
		return s + "a \"\"\"quoted\"\"\" C:\\dir\\\r\n\x00\x1b\x7f\té\"\"\n"
	})
	files, err := plugingen.CodexFiles(root)
	if err != nil {
		t.Fatal(err)
	}
	var text string
	for _, f := range files {
		if f.Path == agentFile("reviewer") {
			text = string(f.Content)
		}
	}
	for _, want := range []string{
		"\ndescription = \"Reviewer \\\"role\\\" \\\\ a\\tb, the read-only reader",
		"\na \\\"\\\"\\\"quoted\\\"\\\"\\\" C:\\\\dir\\\\\\r\n\\u0000\\u001B\\u007F\té\\\"\\\"\n\"\"\"\n",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the file does not hold %q:\n%s", want, text)
		}
	}
}

// What the generator cannot write rightly stops it, naming the file: it never drops a key or a text unseen.
func TestCodexFilesFailsOnAnAgentItCannotWrite(t *testing.T) {
	for name, c := range map[string]struct {
		agent  string
		change func(string) string
		want   string
	}{
		"an unknown key":            {"sweeper", front("permissionMode: plan"), "permissionMode"},
		"a key written twice":       {"sweeper", front("effort: medium"), "effort"},
		"a continuation line":       {"sweeper", front("  more"), "more"},
		"no front matter":           {"sweeper", swap("---\n", ""), "front matter"},
		"a block of text":           {"sweeper", swap("description: ", "description: >\n  "), "description"},
		"a quoted value":            {"sweeper", swap("description: Removal-only", "description: 'Removal-only'"), "description"},
		"a value with a comment":    {"sweeper", swap("cleanup", "cleanup # no"), "description"},
		"no description":            {"sweeper", swap("description:", "model:"), "description"},
		"a name that is not its":    {"sweeper", swap("name: sweeper", "name: cleaner"), "name"},
		"an effort it does not map": {"sweeper", swap("effort: medium", "effort: huge"), "huge"},
		"a skill nothing reads":     {"builder", swap("skills: [test-first]", "skills: [test-first, go-testing]"), "go-testing"},
		"skills not in one line":    {"builder", swap("skills: [test-first]", "skills: test-first"), "skills"},
		"a body that is not text":   {"sweeper", func(s string) string { return s + "\xff\n" }, "UTF-8"},
		"a reworded passage":        {"builder", swap("Follow the `test-first` skill", "Use the `test-first` skill"), "Follow the `test-first` skill"},
		"a claim reworded":          {"reviewer", swap("since you do not read CLAUDE.md", "as you do not read CLAUDE.md"), "since you do not read CLAUDE.md"},
	} {
		t.Run(name, func(t *testing.T) {
			root := changedRepo(t, c.agent, c.change)

			_, err := plugingen.CodexFiles(root)

			if err == nil || !strings.Contains(err.Error(), "agents/"+c.agent+".md") || !strings.Contains(err.Error(), c.want) {
				t.Errorf("CodexFiles = %v, want an error that names agents/%s.md and %q", err, c.agent, c.want)
			}
		})
	}
}
