package settings

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/brand"
)

// wantEngine is how every command of the plugin's hooks names the engine.
const wantEngine = `"${CLAUDE_PLUGIN_DATA}/bin/` + brand.EngineBinaryName + `"`

// pluginCommands are the commands of hooks.json, by event.
func pluginCommands(t *testing.T) map[string][]string {
	t.Helper()
	data, err := PluginHooks()
	if err != nil {
		t.Fatal(err)
	}
	var file struct {
		Hooks map[string][]struct {
			Matcher string
			Hooks   []struct{ Type, Command string }
		}
	}
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatalf("hooks.json is not JSON: %v\n%s", err, data)
	}
	out := map[string][]string{}
	for event, entries := range file.Hooks {
		for _, entry := range entries {
			for _, h := range entry.Hooks {
				if h.Type != "command" {
					t.Errorf("%s: type %q, want command", event, h.Type)
				}
				out[event] = append(out[event], h.Command)
			}
		}
	}
	return out
}

// The plugin carries every hook an install puts in settings.json, and neither holds a SessionEnd
// hook: the sync of longterm-mem is gone (remove-longterm-mem-16).
func TestPluginHooksAreTheInstalledOnes(t *testing.T) {
	doc, err := Parse([]byte(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := doc.Merge("/h/.claude/bin/" + brand.EngineBinaryName); err != nil {
		t.Fatal(err)
	}
	installed, ok := doc.Root()["hooks"].(map[string]interface{})
	if !ok {
		t.Fatal("an install wrote no hooks")
	}

	plugin := pluginCommands(t)

	if _, present := installed["SessionEnd"]; present {
		t.Errorf("an install wrote SessionEnd hooks: %v", installed["SessionEnd"])
	}
	if got := plugin["SessionEnd"]; len(got) != 0 {
		t.Errorf("the plugin has SessionEnd hooks: %v", got)
	}
	for event, entries := range installed {
		want := len(entries.([]interface{})) + wantShellHooks[event]
		if event == "SessionStart" {
			want += 3 // the download of the engine, the ask-first rule and the builder-mode line, which are the plugin's own
		}
		if got := len(plugin[event]); got != want {
			t.Errorf("%s: the plugin has %d commands, want %d", event, got, want)
		}
	}
}

// The plugin's hooks hold no matcher or command for a tool of longterm-mem (remove-longterm-mem-5):
// the plugin never carried the component, and its gate matchers no longer name one. hooks.json is
// generated from the same families, so this is the check of the file the plugin ships.
func TestPluginHooksNameNoToolOfLongtermMem(t *testing.T) {
	data, err := PluginHooks()
	if err != nil {
		t.Fatal(err)
	}
	if text := string(data); strings.Contains(strings.ToLower(text), "longterm") {
		t.Errorf("the plugin's hooks name longterm-mem:\n%s", text)
	}
}

// The plugin's hooks hold no SessionEnd event and no command of the sync trigger. The plugin never
// carried the sync (trysm-launch-11), so this is a guard on the file, not a change of it.
func TestPluginHooksNameNoSessionEndAndNoSyncTrigger(t *testing.T) {
	data, err := PluginHooks()
	if err != nil {
		t.Fatal(err)
	}
	for _, forbidden := range []string{"SessionEnd", "sync-trigger", "session-end"} {
		if strings.Contains(string(data), forbidden) {
			t.Errorf("the plugin's hooks name %q:\n%s", forbidden, data)
		}
	}
}

// A stranger's machine has nothing under ~/.claude of ours: the engine is in the plugin's data folder and
// the contracts in the plugin's root.
func TestPluginHooksNameThePluginsFoldersAndNothingUnderTheHome(t *testing.T) {
	for event, commands := range pluginCommands(t) {
		for _, command := range commands {
			if command != wantDownload && command != wantAskFirst && command != wantBuilderMode && !isShellHook(command) && !strings.Contains(command, wantEngine) {
				t.Errorf("%s: the command does not run %s:\n%s", event, wantEngine, command)
			}
			for _, forbidden := range []string{"~/", "$HOME", ".claude/bin", ".claude/skills", "&>", "@"} {
				// The ask-first hook reads the CLAUDE.md of the Claude directory to tell whether it holds the rule
				// already; on a machine with nothing of ours there it prints the rule. The builder-mode hook reads
				// the same file to tell whether the build mode is `builder`.
				if (command == wantAskFirst || command == wantBuilderMode) && (forbidden == "$HOME" || forbidden == "~/") {
					continue
				}
				if strings.Contains(command, forbidden) {
					t.Errorf("%s: the command holds %q:\n%s", event, forbidden, command)
				}
			}
		}
	}
}

// wantShellHooks is how many hooks of each event are the playbook layer's (trysm-standalone-2): scripts of the
// plugin that run no engine.
var wantShellHooks = map[string]int{"SessionStart": 2, "PreToolUse": 15, "PostToolUse": 1}

// shellScripts are the scripts of the plugin's hooks folder that those hooks run.
var shellScripts = []string{"session-start.sh", "adopt.sh", "ask.sh", "commit-check.sh", "capture.sh"}

// isShellHook reports whether command is one of the playbook layer's hooks: sh and the path of its script.
func isShellHook(command string) bool {
	for _, script := range shellScripts {
		if command == `sh "${CLAUDE_PLUGIN_ROOT}/hooks/`+script+`"` {
			return true
		}
	}
	return false
}

// wantDownload and wantAskFirst are the commands that do not run the engine: the first is what puts it there,
// and the second has to reach the session that downloads it (trysm-ask-first-3).
const (
	wantDownload = `sh "${CLAUDE_PLUGIN_ROOT}/hooks/fetch-engine.sh"`
	wantAskFirst = `grep -qsF -f "${CLAUDE_PLUGIN_ROOT}/hooks/ask-first.md" "${CLAUDE_CONFIG_DIR:-$HOME/.claude}/CLAUDE.md" || cat "${CLAUDE_PLUGIN_ROOT}/hooks/ask-first.md"`
	// wantBuilderMode is the line that names the builder to launch, printed only in the build mode `builder`
	// (trysm-first-use-1).
	wantBuilderMode = `[ "$(sed -n -E 's/^[[:space:]]*(([-*+]|[0-9]+\.)[[:space:]]+)?Build mode: ([a-z]+)[[:space:]]*$/\3/p' "${CLAUDE_CONFIG_DIR:-$HOME/.claude}/CLAUDE.md" "${CLAUDE_PROJECT_DIR:-.}/CLAUDE.local.md" 2>/dev/null | tail -n 1)" = builder ] && cat "${CLAUDE_PLUGIN_ROOT}/hooks/builder-mode.md" || true`
)

// A SessionStart hook with no matcher runs when a session starts, resumes, is cleared or is compacted, and
// what it prints is added to the session. An install from a clone has the rule in CLAUDE.md, not as a hook.
func TestPluginHooksAddTheAskFirstRuleToEverySession(t *testing.T) {
	data, err := PluginHooks()
	if err != nil {
		t.Fatal(err)
	}
	var file struct {
		Hooks map[string][]struct {
			Matcher *string
			Hooks   []struct{ Command string }
		}
	}
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatal(err)
	}
	var found int
	for event, entries := range file.Hooks {
		for _, entry := range entries {
			for _, h := range entry.Hooks {
				if h.Command != wantAskFirst {
					continue
				}
				found++
				if event != "SessionStart" || entry.Matcher != nil {
					t.Errorf("the rule is under %s with matcher %v, want SessionStart with none", event, entry.Matcher)
				}
			}
		}
	}
	if found != 1 {
		t.Errorf("%d commands print the ask-first rule, want 1", found)
	}

	doc, err := Parse([]byte(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := doc.Merge("/h/.claude/bin/" + brand.EngineBinaryName); err != nil {
		t.Fatal(err)
	}
	if installed := commandsIn(t, doc); strings.Contains(installed, "ask-first.md") || strings.Contains(installed, "builder-mode.md") {
		t.Errorf("an install writes the plugin's rule:\n%s", installed)
	}
}

func TestPluginHooksDownloadTheEngineAtTheStartOfASession(t *testing.T) {
	var downloads int
	for event, commands := range pluginCommands(t) {
		for _, command := range commands {
			if command == wantDownload {
				downloads++
				if event != "SessionStart" {
					t.Errorf("the download is under %s", event)
				}
			}
		}
	}
	if downloads != 1 {
		t.Errorf("%d commands download the engine, want 1", downloads)
	}
}

func TestPluginHooksHandTheContractsOfThePluginRoot(t *testing.T) {
	all := ""
	for _, commands := range pluginCommands(t) {
		all += strings.Join(commands, "\n") + "\n"
	}
	for _, want := range []string{
		`--contract-file "${CLAUDE_PLUGIN_ROOT}/skills/_shared/minimalism-contract.md"`,
		`--contract-path "${CLAUDE_PLUGIN_ROOT}/skills/_shared/minimalism-contract.md"`,
		`--contract-path "${CLAUDE_PLUGIN_ROOT}/skills/_shared/anti-generic-design.md"`,
	} {
		if !strings.Contains(all, want) {
			t.Errorf("no command has %s:\n%s", want, all)
		}
	}
}

// A registry row names the file of the contract that an agent is to read. In a project of a plugin install that
// file is the plugin's copy: the default path of the row, skills/_shared/<contract>.md, is under a folder the
// project does not hold (U4 of trysm-cleanup).
func TestPluginPropagateHooksNameThePluginsCopyOfTheirContract(t *testing.T) {
	propagating := 0
	for _, command := range pluginCommands(t)["UserPromptSubmit"] {
		if !strings.Contains(command, " propagate ") {
			continue
		}
		propagating++
		var want string
		switch {
		case strings.Contains(command, "--embedded-contract anti-generic-design"):
			want = `--contract-path "${CLAUDE_PLUGIN_ROOT}/skills/_shared/anti-generic-design.md"`
		case strings.Contains(command, `--contract-file "${CLAUDE_PLUGIN_ROOT}/skills/_shared/minimalism-contract.md"`):
			want = `--contract-path "${CLAUDE_PLUGIN_ROOT}/skills/_shared/minimalism-contract.md"`
		default:
			t.Errorf("a propagate hook of a contract the test does not know:\n%s", command)
			continue
		}
		if got := strings.Count(command, "--contract-path"); got != 1 || !strings.Contains(command, want) {
			t.Errorf("the hook has %d --contract-path flags, want exactly %s:\n%s", got, want, command)
		}
	}
	if propagating != 2 {
		t.Errorf("%d propagate hooks, want 2", propagating)
	}

	doc, err := Parse([]byte(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := doc.Merge("/h/.claude/bin/" + brand.EngineBinaryName); err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(commandsIn(t, doc), "\n") {
		if strings.Contains(line, " propagate ") && strings.Contains(line, "--contract-path") {
			t.Errorf("an install changed its propagate hook:\n%s", line)
		}
	}
}

// The hooks of the plugin that judge an Agent call by its agent say they are the plugin's, so that they
// leave an agent of the user's alone (trysm-launch-48); the ones an install writes do not.
func TestOnlyThePluginsAgentHooksJudgeThePluginsAgentsAlone(t *testing.T) {
	judging := 0
	for _, command := range pluginCommands(t)["PreToolUse"] {
		if strings.Contains(command, " gate-task ") || strings.Contains(command, " roles builder-guard") {
			judging++
			if !strings.Contains(command, " --plugin") {
				t.Errorf("the plugin's hook judges every agent of its role:\n%s", command)
			}
		} else if strings.Contains(command, "--plugin") {
			t.Errorf("a hook that judges no agent has --plugin:\n%s", command)
		}
	}
	if judging != 3 {
		t.Errorf("%d hooks of the plugin judge an agent, want 3", judging)
	}

	doc, err := Parse([]byte(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := doc.Merge("/h/.claude/bin/" + brand.EngineBinaryName); err != nil {
		t.Fatal(err)
	}
	installed, err := json.Marshal(doc.Root())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(installed), "--plugin") {
		t.Errorf("an install writes a plugin's hook:\n%s", installed)
	}
}

// An installation with the plugin and the owner rules block of `trysm apply` holds the ask-first line in
// CLAUDE.md already, and the plugin's hook prints it a second time (U4 of trysm-cleanup). It runs the command
// of hooks.json as Claude Code does, with the plugin's root, and prints the rule unless the CLAUDE.md of the
// Claude directory the session reads holds it.
func TestThePluginsAskFirstHookPrintsTheRuleOnceWhereTheOwnerRulesHoldIt(t *testing.T) {
	const rule = "Before writing code, read the repository for what the request leaves out; never invent a missing definition."
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "hooks"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "hooks", "ask-first.md"), []byte(rule+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	block := "<!-- BEGIN owner rules -->\n## Rules\n\n- " + rule + "\n<!-- END owner rules -->\n"

	for _, c := range []struct {
		name      string
		homeFile  *string // the CLAUDE.md of $HOME/.claude
		otherFile *string // the CLAUDE.md of a CLAUDE_CONFIG_DIR, when there is one
		printed   bool
	}{
		{"a machine with no CLAUDE.md", nil, nil, true},
		{"a CLAUDE.md that holds other rules", ptr("- Reply in the language of the owner.\n"), nil, true},
		{"the owner rules block of apply", ptr(block), nil, false},
		{"the block of an older apply that worded the line otherwise", ptr("- Before writing code, ask.\n"), nil, true},
		{"a config dir that holds the rule", nil, ptr(block), false},
		{"a config dir that does not, while the home one does", ptr(block), ptr("- Reply briefly.\n"), true},
	} {
		t.Run(c.name, func(t *testing.T) {
			home := t.TempDir()
			env := append(os.Environ(), "HOME="+home, "CLAUDE_PLUGIN_ROOT="+root, "CLAUDE_CONFIG_DIR=")
			write := func(dir string, text *string) {
				if text == nil {
					return
				}
				if err := os.MkdirAll(dir, 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dir, "CLAUDE.md"), []byte(*text), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			write(filepath.Join(home, ".claude"), c.homeFile)
			if c.otherFile != nil {
				other := filepath.Join(t.TempDir(), "instance")
				write(other, c.otherFile)
				env = append(env, "CLAUDE_CONFIG_DIR="+other)
			}
			command := ""
			for _, entry := range pluginCommands(t)["SessionStart"] {
				if strings.Contains(entry, "ask-first.md") {
					command = entry
				}
			}
			if command == "" {
				t.Fatal("no SessionStart command prints the ask-first rule")
			}
			cmd := exec.Command("sh", "-c", command)
			cmd.Env = env
			out, err := cmd.Output()
			if err != nil {
				t.Fatalf("the hook failed: %v", err)
			}
			if printed := string(out) == rule+"\n"; printed != c.printed || (!printed && len(out) != 0) {
				t.Errorf("the hook printed %q, want the rule printed = %v", out, c.printed)
			}
		})
	}
}

func ptr(s string) *string { return &s }

// A session with the build mode `builder` is told which builder to launch, and one with the mode `main` is
// told nothing (trysm-first-use-1). It runs the command of hooks.json as Claude Code does: the last line
// `Build mode: <mode>` of the CLAUDE.local.md of the project, else of the CLAUDE.md of the Claude directory,
// is the mode, and only `builder` prints the line; no such line, another mode, or no file prints nothing and
// does not fail (trysm-first-use-7).
func TestThePluginsBuilderModeHookPrintsItsLineOnlyInTheModeBuilder(t *testing.T) {
	const line = "When the build mode is `builder`, launch the agent `trysm:builder`."
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "hooks"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "hooks", "builder-mode.md"), []byte(line+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	command := ""
	var found int
	for _, entry := range pluginCommands(t)["SessionStart"] {
		if strings.Contains(entry, "builder-mode.md") {
			command = entry
			found++
		}
	}
	if found != 1 {
		t.Fatalf("%d SessionStart commands print the builder-mode line, want 1", found)
	}
	if command != wantBuilderMode {
		t.Fatalf("the builder-mode command is\n%s\nwant\n%s", command, wantBuilderMode)
	}

	for _, c := range []struct {
		name    string
		global  *string // the CLAUDE.md of $HOME/.claude
		config  *string // the CLAUDE.md of a CLAUDE_CONFIG_DIR, when there is one
		local   *string // the CLAUDE.local.md of the project
		printed bool
	}{
		{"no file at all", nil, nil, nil, false},
		{"the mode main", ptr("- Build mode: main\n"), nil, nil, false},
		{"other rules only", ptr("- Reply briefly.\n"), nil, nil, false},
		{"the mode builder in the home", ptr("- Build mode: builder\n"), nil, nil, true},
		{"the mode builder in a config dir", nil, ptr("Build mode: builder\n"), nil, true},
		{"a config dir with the mode main, the home with builder", ptr("Build mode: builder\n"), ptr("Build mode: main\n"), nil, false},
		{"the mode builder in the local file of the project", ptr("Build mode: main\n"), nil, ptr("Build mode: builder\n"), true},
		{"the mode main in the local file only", nil, nil, ptr("Build mode: main\n"), false},
		// The local file wins over the one of the Claude directory (46e606e27dd7-2/F1, -3/F1).
		{"the mode main in the local file, builder in the home", ptr("- Build mode: builder\n"), nil, ptr("Build mode: main\n"), false},
		{"the mode main in the local file, builder in a config dir", nil, ptr("- Build mode: builder\n"), ptr("Build mode: main\n"), false},
		{"the mode builder in the local file, main in the home", ptr("- Build mode: main\n"), nil, ptr("- Build mode: builder\n"), true},
		{"the last mode line of a file", ptr("- Build mode: builder\n- Build mode: main\n"), nil, nil, false},
		{"a local file with no mode line leaves the home one", ptr("- Build mode: builder\n"), nil, ptr("Reply briefly.\n"), true},
		// Only a line that is the mode counts (46e606e27dd7-2/F3, -3/F2).
		{"a word that starts with builder", ptr("- Build mode: builders\n"), nil, nil, false},
		{"a mode word that continues", ptr("- Build mode: builder-lite\n"), nil, nil, false},
		{"prose that mentions the mode", ptr("Switch to Build mode: builder when a unit is risky.\n"), nil, nil, false},
		{"a list of options", ptr("- Build mode: builder | main\n"), nil, nil, false},
		{"an indented list item", ptr("  - Build mode: builder\n"), nil, nil, true},
		// Any list marker of Markdown may come first (13b644384825-2/F1).
		{"a star marker in the local file, builder in the home", ptr("- Build mode: builder\n"), nil, ptr("* Build mode: main\n"), false},
		{"a plus marker", ptr("+ Build mode: builder\n"), nil, nil, true},
		{"a star marker", ptr("* Build mode: builder\n"), nil, nil, true},
		{"a numbered marker", ptr("1. Build mode: builder\n"), nil, nil, true},
		{"a numbered marker in the local file, builder in the home", ptr("- Build mode: builder\n"), nil, ptr("12. Build mode: main\n"), false},
	} {
		t.Run(c.name, func(t *testing.T) {
			home, project := t.TempDir(), t.TempDir()
			env := append(os.Environ(), "HOME="+home, "CLAUDE_PLUGIN_ROOT="+root, "CLAUDE_CONFIG_DIR=", "CLAUDE_PROJECT_DIR="+project)
			write := func(dir, name string, text *string) {
				if text == nil {
					return
				}
				if err := os.MkdirAll(dir, 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dir, name), []byte(*text), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			write(filepath.Join(home, ".claude"), "CLAUDE.md", c.global)
			if c.config != nil {
				other := filepath.Join(t.TempDir(), "instance")
				write(other, "CLAUDE.md", c.config)
				env = append(env, "CLAUDE_CONFIG_DIR="+other)
			}
			write(project, "CLAUDE.local.md", c.local)
			cmd := exec.Command("sh", "-c", command)
			cmd.Env = env
			out, err := cmd.Output()
			if err != nil {
				t.Fatalf("the hook failed: %v", err)
			}
			want := ""
			if c.printed {
				want = line + "\n"
			}
			if string(out) != want {
				t.Errorf("the hook printed %q, want %q", out, want)
			}
		})
	}
}

// The playbook layer's hooks are those of andresfrei/playbook v5.11.5, with the same events, matchers and filters
// (trysm-standalone-2): the rules and the wiki README at the start of a session, the advice to audit, the question
// before a delivery, the check of the wiki before a commit, and the record of an answered dialog.
func TestPluginHooksCarryThePlaybookLayersHooks(t *testing.T) {
	data, err := PluginHooks()
	if err != nil {
		t.Fatal(err)
	}
	type hook struct {
		Type      string
		If        string `json:"if"`
		Command   string
		OnFailure string `json:"onFailure"`
	}
	var file struct {
		Hooks map[string][]struct {
			Matcher *string
			Hooks   []hook
		}
	}
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatal(err)
	}
	run := func(script string) string { return `sh "${CLAUDE_PLUGIN_ROOT}/hooks/` + script + `"` }

	// found collects the hooks of one event that run a script of the layer, with the matcher of their entry.
	type found struct {
		matcher *string
		hook    hook
		group   int
	}
	layer := map[string][]found{}
	for event, entries := range file.Hooks {
		for i, entry := range entries {
			for _, h := range entry.Hooks {
				if isShellHook(h.Command) {
					layer[event] = append(layer[event], found{entry.Matcher, h, i})
				}
			}
		}
	}
	for event, want := range wantShellHooks {
		if got := len(layer[event]); got != want {
			t.Errorf("%s has %d hooks of the layer, want %d", event, got, want)
		}
	}

	start := layer["SessionStart"]
	if len(start) == 2 {
		if start[0].hook.Command != run("session-start.sh") || start[1].hook.Command != run("adopt.sh") || start[0].group != start[1].group {
			t.Errorf("SessionStart: want session-start.sh and adopt.sh in one entry, got %+v", start)
		}
		for _, f := range start {
			if f.matcher != nil || f.hook.If != "" {
				t.Errorf("SessionStart: %s has a matcher or a filter, so it would not run in every session", f.hook.Command)
			}
		}
	}

	var asks, commits []string
	for _, f := range layer["PreToolUse"] {
		if f.matcher == nil || *f.matcher != "Bash" {
			t.Errorf("PreToolUse: %s is not under the matcher Bash", f.hook.Command)
		}
		switch f.hook.Command {
		case run("ask.sh"):
			asks = append(asks, f.hook.If)
			if f.hook.OnFailure != "block" {
				t.Errorf("PreToolUse: ask.sh with %s does not block when it fails, so a failure would let a delivery through", f.hook.If)
			}
		case run("commit-check.sh"):
			commits = append(commits, f.hook.If)
			if f.hook.OnFailure != "" {
				t.Errorf("PreToolUse: commit-check.sh blocks when it fails, but it lets a commit through on an error of its own")
			}
		default:
			t.Errorf("PreToolUse: the layer's hook %s is not ask.sh or commit-check.sh", f.hook.Command)
		}
	}
	wantAsks := []string{
		"Bash(git push*)", "Bash(git * push*)", "Bash(gh pr create*)", "Bash(gh pr merge*)", "Bash(gh * pr create*)",
		"Bash(gh * pr merge*)", "Bash(gh release create*)", "Bash(gh release edit*)", "Bash(gh release delete*)",
		"Bash(gh release upload*)", "Bash(gh * release *)", "Bash(gh api*)", "Bash(gh * api*)",
	}
	if strings.Join(asks, "\n") != strings.Join(wantAsks, "\n") {
		t.Errorf("ask.sh runs for %q, want %q", asks, wantAsks)
	}
	if got := strings.Join(commits, "\n"); got != "Bash(git commit*)\nBash(git * commit*)" {
		t.Errorf("commit-check.sh runs for %q", commits)
	}

	for _, f := range layer["PostToolUse"] {
		if f.matcher == nil || *f.matcher != "AskUserQuestion" || f.hook.Command != run("capture.sh") {
			t.Errorf("PostToolUse: want capture.sh under AskUserQuestion, got %+v", f)
		}
	}

	doc, err := Parse([]byte(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := doc.Merge("/h/.claude/bin/" + brand.EngineBinaryName); err != nil {
		t.Fatal(err)
	}
	if installed := commandsIn(t, doc); strings.Contains(installed, "ask.sh") || strings.Contains(installed, "session-start.sh") {
		t.Errorf("an install writes the plugin's hooks:\n%s", installed)
	}
}
