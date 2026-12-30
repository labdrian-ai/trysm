package guard

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// The overlay targets Claude Code, and Codex CLI with the plugin of its own that plugin-generate writes
// (trysm-codex-2). OpenCode, Pi and Hermes (playbook-v5-convergence-7) are retired targets: no Go file of the
// engine names one, so no code of the engine can still deploy to it, read its files or say it supports it.
// Codex, which playbook-v5-convergence-6 retired too, is supported again as experimental (trysm-codex-2, -4) and
// may be named only by the files that serve its plugin. This guard reads every .go file under engine/ and fails on a
// line that names a retired target as a word: codex, opencode, pi, gentle-pi, hermes, the variable CODEX_HOME, and
// the two packages that served Pi, pipkg and piguard.
//
// "labdrian-orchestrator-opencode" is not a mention: it is the name of an earlier work of this
// repository (odd/tasks/labdrian-orchestrator-opencode.md), which comments cite as the place a decision
// was made, and it is taken out of the line before the line is read.
//
// A file or directory in servesCodex may name Codex and CODEX_HOME, and no other retired target; each entry
// says why. An exemption is deleted with the last mention it covers: one that covers none fails the guard, so none is
// left behind (the way knownDebt works in architecture_test.go).
var retiredTarget = regexp.MustCompile(`(?i)(?:^|[^\w-])(codex_home|codex|opencode|hermes|pipkg|piguard|gentle-pi|pi)(?:$|[^\w])`)

// citedWork is the earlier work whose name holds a retired target.
const citedWork = "labdrian-orchestrator-opencode"

// codexName is what an exempt file may name. It takes the hyphen after it, which would hide the next word from
// retiredTarget, as in codex-pi.
var codexName = regexp.MustCompile(`(?i)codex(_home)?-?`)

// servesCodex maps a path under engine/, or a directory with a trailing slash, to the reason it may name Codex.
var servesCodex = map[string]string{
	"cmd/hook_codex.go":                     "what the hooks on an agent launch do for Codex",
	"cmd/hook_codex_test.go":                "tests the hooks on an agent launch of Codex",
	"cmd/hook_codex_edit_test.go":           "tests the hooks on an edit of Codex and its stop",
	"hookwire/codex.go":                     "reads the launch of an agent in Codex",
	"hookwire/codex_test.go":                "tests the launch of an agent in Codex",
	"hookwire/codex_patch.go":               "reads the files a patch of Codex names",
	"hookwire/codex_patch_test.go":          "tests the files a patch of Codex names",
	"cmd/plugin_codex_test.go":              "pins what plugin-generate says of the plugin for Codex",
	"cmd/plugin_generate.go":                "the verb writes the plugin for Codex",
	"cmd/plugin_release_test.go":            "tests that a release writes into the plugin for Codex",
	"plugingen/release.go":                  "a release publishes the plugin for Codex too",
	"plugingen/release_test.go":             "tests what a release writes into the plugin for Codex",
	"shelltest/publish_release_test.go":     "tests that the published commit holds the plugin for Codex",
	"shelltest/codex_checks_test.go":        "tests the script that CI runs over the checks of the plugin for Codex",
	"plugingen/codex.go":                    "writes the plugin for Codex",
	"plugingen/codex_export_test.go":        "shows the table of texts to the tests of the plugin for Codex",
	"plugingen/codex_test.go":               "tests the plugin for Codex",
	"plugingen/codex_session_start_test.go": "tests the session start of the plugin for Codex",
	"plugingen/codex_setup_test.go":         "tests the setup of agents and command rules in Codex",
	"plugingen/codex_texts.go":              "the table of texts of the plugin for Codex",
	"plugingen/codex_texts_test.go":         "tests the texts of the plugin for Codex",
	"plugingen/plugingen_test.go":           "its fixture repository holds the manifest of the plugin for Codex",
	"settings/plugin_hooks_codex.go":        "the hooks of the plugin for Codex",
	"settings/plugin_hooks_codex_test.go":   "tests the hooks of the plugin for Codex",
}

// judgeLine reports whether line of the file at path names a retired target it may not, and the key of the
// exemption that let it name Codex, empty when it used none.
func judgeLine(path, line string) (refused bool, used string) {
	line = strings.ReplaceAll(line, citedWork, "")
	if !retiredTarget.MatchString(line) {
		return false, ""
	}
	key, exempt := exemptionOf(path)
	if !exempt {
		return true, ""
	}
	rest := codexName.ReplaceAllString(line, " ")
	if rest == line {
		return true, ""
	}
	return retiredTarget.MatchString(rest), key
}

func TestNoGoFileOfTheEngineNamesARetiredTarget(t *testing.T) {
	covered := map[string]bool{}
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		slash := filepath.ToSlash(path)
		if d.IsDir() || !strings.HasSuffix(slash, ".go") || slash == "architecture_retired_targets_test.go" {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for i, line := range strings.Split(string(data), "\n") {
			refused, key := judgeLine(slash, line)
			if key != "" {
				covered[key] = true
			}
			if !refused {
				continue
			}
			t.Errorf("%s:%d names a retired target: %s", slash, i+1, strings.TrimSpace(line))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	var unused []string
	for key := range servesCodex {
		if !covered[key] {
			unused = append(unused, key)
		}
	}
	sort.Strings(unused)
	for _, key := range unused {
		t.Errorf("%s is exempt (%s) and names no Codex: delete the exemption", key, servesCodex[key])
	}
}

// TestTheRetiredTargetGuardReadsWordsAndNotPartsOfWords pins the reading of a line: the names are found as
// words, and a word that only holds one is not a mention.
func TestTheRetiredTargetGuardReadsWordsAndNotPartsOfWords(t *testing.T) {
	for line, want := range map[string]bool{
		`runs under Codex`:                        true,
		`.opencode/skills`:                        true,
		`the Pi package`:                          true,
		`gentle-pi child`:                         true,
		`a Hermes section`:                        true,
		`"CODEX_HOME", "STATE_DIR"`:               true,
		`pipkg build`:                             true,
		`"pi"`:                                    true,
		`api, pivot, pie, spice, piped, topic`:    false,
		`CODEXES and opencodes are other words`:   false,
		`labdrian-orchestrator-opencode T46`:      false,
		`a pi-claude-cli id`:                      true,
		fmt.Sprintf("%s and Pi", citedWork):       true,
		`no mention of a runtime, only of Claude`: false,
	} {
		if got := retiredTarget.MatchString(strings.ReplaceAll(line, citedWork, "")); got != want {
			t.Errorf("%q: names a retired target = %v, want %v", line, got, want)
		}
	}
}

// An exempt file serves Codex: the retired targets stay forbidden in it (trysm-codex-10).
func TestAFileThatServesCodexStillNamesNoRetiredTarget(t *testing.T) {
	const served, other = "settings/plugin_hooks_codex.go", "settings/plugin_hooks.go"
	for _, c := range []struct {
		path, line        string
		refused, exempted bool
	}{
		{served, `the plugin for Codex`, false, true},
		{served, `"CODEX_HOME"`, false, true},
		{served, `.codex-plugin/plugin.json`, false, true},
		{served, `opencode`, true, false},
		{served, `Codex and Pi`, true, true},
		{served, `codex/pi`, true, true},
		{served, `codex hermes`, true, true},
		{served, `codex-pi`, true, true},
		{served, `trysm-codex-opencode beside Codex`, true, true},
		{served, `pi-codex`, true, true},
		{served, `gentle-pi beside Codex`, true, true},
		{served, `nothing named`, false, false},
		{other, `the plugin for Codex`, true, false},
		{other, `"CODEX_HOME"`, true, false},
	} {
		refused, key := judgeLine(c.path, c.line)
		if refused != c.refused || (key != "") != c.exempted {
			t.Errorf("%s, %q: refused %v by exemption %q, want refused %v and exempted %v", c.path, c.line, refused, key, c.refused, c.exempted)
		}
	}
}

// exemptionOf is the key of the exemption that covers path, and whether one does.
func exemptionOf(path string) (string, bool) {
	if _, ok := servesCodex[path]; ok {
		return path, true
	}
	for key := range servesCodex {
		if strings.HasSuffix(key, "/") && strings.HasPrefix(path, key) {
			return key, true
		}
	}
	return "", false
}
