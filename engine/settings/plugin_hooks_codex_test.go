package settings

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// hookEntry is an entry of a hooks file, with every field of its hooks.
type hookEntry struct {
	Matcher string
	Hooks   []map[string]any
}

func hookFile(t *testing.T, data []byte) map[string][]hookEntry {
	t.Helper()
	var file struct{ Hooks map[string][]hookEntry }
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatalf("not a hooks file: %v\n%s", err, data)
	}
	return file.Hooks
}

// byEvent is a line "<matcher> <command>" for each hook of each event.
func byEvent(t *testing.T, hooks map[string][]hookEntry) map[string][]string {
	t.Helper()
	out := map[string][]string{}
	for event, entries := range hooks {
		for _, entry := range entries {
			for _, hook := range entry.Hooks {
				command, _ := hook["command"].(string)
				out[event] = append(out[event], entry.Matcher+" "+command)
			}
		}
	}
	return out
}

// The two commands that read a file of the user read in Codex that of CODEX_HOME, and the build mode is read
// by the script of the session start, so that the two agree (trysm-codex-12, -14).
var codexOwnCommands = map[string]string{
	` d=${CODEX_HOME:-$HOME/.codex}; f=$d/AGENTS.override.md; [ -f "$f" ] && grep -qs '[^[:space:]]' "$f" || f=$d/AGENTS.md; grep -qsF -f "${CLAUDE_PLUGIN_ROOT}/hooks/ask-first.md" "$f" || cat "${CLAUDE_PLUGIN_ROOT}/hooks/ask-first.md"`: "/hooks/ask-first.md",
	` [ "$(sh "${CLAUDE_PLUGIN_ROOT}/hooks/session-start.sh" build-mode)" = builder ] && cat "${CLAUDE_PLUGIN_ROOT}/hooks/builder-mode.md" || true`:                                                                                          "/hooks/builder-mode.md",
}

// The hook that denies a delivery blocks the call when it fails, which Codex does only on status 2
// (trysm-codex-15).
const codexAsk = `sh "${CLAUDE_PLUGIN_ROOT}/hooks/ask.sh" || { echo 'trysm: the hook that judges a delivery failed, so this command is blocked.' >&2; exit 2; }`

// The hooks of the plugin for Codex are those of the Claude Code plugin, split by what they run, less the
// ones on tools Codex has not and with one entry per script (trysm-codex-10).
func TestCodexHooksAreThoseOfTheClaudePluginSplitByWhatTheyRun(t *testing.T) {
	shell, engine, err := CodexPluginHooks()
	if err != nil {
		t.Fatal(err)
	}
	claude, err := PluginHooks()
	if err != nil {
		t.Fatal(err)
	}

	wantShell, wantEngineHooks := map[string][]string{}, map[string][]string{}
	for event, lines := range byEvent(t, hookFile(t, claude)) {
		for _, line := range lines {
			if strings.HasPrefix(line, "Skill|Read ") || strings.HasPrefix(line, "AskUserQuestion ") {
				continue
			}
			to := wantShell
			if strings.Contains(line, wantEngine) {
				to = wantEngineHooks
			}
			for command, file := range codexOwnCommands {
				if strings.Contains(line, file) {
					line = command
				}
			}
			// The entries on an agent launch match its tool in Codex, and the guard has a command of its own.
			if rest, ok := strings.CutPrefix(line, "Agent "); ok {
				line = "spawn_agent$ " + rest
				if strings.Contains(line, BuilderGuardIdentity) {
					line = "spawn_agent$ " + codexBuilderGuardCommand()
				}
			}
			// Codex sets no CLAUDE_PROJECT_DIR, and one of a session of Claude Code would name another project
			// (trysm-codex-19): the folder is that of the hook.
			line = strings.NewReplacer("${CLAUDE_PROJECT_DIR:-.}", ".", "${CLAUDE_PROJECT_DIR:-$PWD}", "$PWD").Replace(line)
			if strings.Contains(line, "/hooks/ask.sh") {
				line = "Bash " + codexAsk
			}
			if !slices.Contains(to[event], line) {
				to[event] = append(to[event], line)
			}
		}
	}
	for name, c := range map[string]struct {
		data []byte
		want map[string][]string
	}{"shell": {shell, wantShell}, "engine": {engine, wantEngineHooks}} {
		got := byEvent(t, hookFile(t, c.data))
		if len(got) == 0 || len(got) != len(c.want) {
			t.Errorf("%s: events %v, want %v", name, got, c.want)
		}
		for event, want := range c.want {
			if !slices.Equal(got[event], want) {
				t.Errorf("%s, %s:\n%q\nwant\n%q", name, event, got[event], want)
			}
		}
		for event, entries := range hookFile(t, c.data) {
			for _, entry := range entries {
				for _, hook := range entry.Hooks {
					for _, field := range []string{"if", "onFailure"} {
						if _, ok := hook[field]; ok {
							t.Errorf("%s, %s: a hook has %q", name, event, field)
						}
					}
				}
			}
		}
	}

	if strings.Contains(string(shell)+string(engine), "CLAUDE_PROJECT_DIR") {
		t.Error("a hook for Codex reads CLAUDE_PROJECT_DIR")
	}
	// Each script of the layer that Claude Code runs under several filters is one entry, and capture.sh,
	// which only AskUserQuestion runs, is none.
	wantBash := []string{
		"Bash " + codexAsk,
		`Bash sh "${CLAUDE_PLUGIN_ROOT}/hooks/commit-check.sh"`,
	}
	if got := byEvent(t, hookFile(t, shell))["PreToolUse"]; !slices.Equal(got, wantBash) {
		t.Errorf("the shell hooks before a tool are %q, want %q", got, wantBash)
	}
	if strings.Contains(string(shell), "capture.sh") {
		t.Error("capture.sh is run")
	}
	// The session start alone sets how much of its output Codex gives the model.
	limits := map[string]any{}
	for _, data := range [][]byte{shell, engine} {
		for _, entries := range hookFile(t, data) {
			for _, entry := range entries {
				for _, hook := range entry.Hooks {
					if limit, ok := hook["additionalContextLimit"]; ok {
						limits[hook["command"].(string)] = limit
					}
				}
			}
		}
	}
	if want := map[string]any{`sh "${CLAUDE_PLUGIN_ROOT}/hooks/session-start.sh"`: float64(8000)}; !reflect.DeepEqual(limits, want) {
		t.Errorf("limits = %v, want %v", limits, want)
	}
}
