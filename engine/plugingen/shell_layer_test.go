package plugingen_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The scripts of the shell layer are run from their sources, which the generator copies to the plugin
// whole (TestTheCommittedPluginIsUpToDate keeps the two equal).
func shellSource(t *testing.T, rel string) string {
	t.Helper()
	abs, err := filepath.Abs(filepath.Join("shell", filepath.FromSlash(rel)))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(abs); err != nil {
		t.Fatal(err)
	}
	return abs
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

const decisionsHeader = "| ID | Date | Decision | Who | Their words |\n|---|---|---|---|---|\n"

// layout is a project with the wiki folders named by trysm-standalone-3 and -4: each folder in folders
// holds a README.md, a work with a spec, and as many decisions as the number after its name says.
type layout struct {
	name    string
	folders map[string]int
	bare    []string // folders with no README.md
	want    string   // the wiki folder the layer reads, relative to the project
}

var layouts = []layout{
	{name: "only docs/playbook", folders: map[string]int{"docs/playbook": 2}, want: "docs/playbook"},
	{name: "only docs/trysm", folders: map[string]int{"docs/trysm": 3}, want: "docs/trysm"},
	{name: "neither", want: "docs/trysm"},
	{name: "both", folders: map[string]int{"docs/playbook": 2, "docs/trysm": 3}, want: "docs/playbook"},
	{name: "a bare docs/playbook and docs/trysm", folders: map[string]int{"docs/trysm": 3}, bare: []string{"docs/playbook"}, want: "docs/trysm"},
	{name: "a bare docs/playbook alone", bare: []string{"docs/playbook"}, want: "docs/playbook"},
}

func (l layout) build(t *testing.T) string {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for folder, decisions := range l.folders {
		writeFile(t, filepath.Join(root, folder, "README.md"), "# Wiki\n[a](works/a/spec.md)\n")
		writeFile(t, filepath.Join(root, folder, "works", "a", "spec.md"), "# Spec\n")
		rows := decisionsHeader
		for i := 1; i <= decisions; i++ {
			rows += "| a-" + string(rune('0'+i)) + " | d | x | O | \"yes\" |\n"
		}
		writeFile(t, filepath.Join(root, folder, "works", "a", "decisions.md"), rows)
	}
	for _, folder := range l.bare {
		if err := os.MkdirAll(filepath.Join(root, folder), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestWikiDirNamesTheFolderAProjectHolds(t *testing.T) {
	lib := shellSource(t, "scripts/wiki-dir.sh")
	for _, l := range layouts {
		t.Run(l.name, func(t *testing.T) {
			root := l.build(t)
			out, err := exec.Command("sh", "-c", `. "$1"; wiki_dir "$2"`, "sh", lib, root).CombinedOutput()
			if err != nil {
				t.Fatalf("%v: %s", err, out)
			}
			if got := strings.TrimSpace(string(out)); got != l.want {
				t.Errorf("wiki_dir = %q, want %q", got, l.want)
			}
		})
	}
}

// With no argument check-wiki.sh checks the wiki folder of the current directory, and says how many
// decisions it holds: the number of the folder it reads, so the count tells which one that was.
func TestCheckWikiReadsTheFolderOfTheProjectWhenGivenNone(t *testing.T) {
	script := shellSource(t, "scripts/check-wiki.sh")
	for _, l := range layouts {
		t.Run(l.name, func(t *testing.T) {
			root := l.build(t)
			cmd := exec.Command("sh", script)
			cmd.Dir = root
			out, err := cmd.CombinedOutput()
			text := string(out)
			if len(l.folders) == 0 {
				// A wiki that is not there has no README.md to check, and the message names the folder.
				if err == nil || !strings.Contains(text, "FAIL "+l.want+" has no README.md") {
					t.Errorf("want a failure naming %s, got %v: %s", l.want, err, text)
				}
				return
			}
			want := "check-wiki passed: " + string(rune('0'+l.folders[l.want])) + " decisions"
			if err != nil || !strings.Contains(text, want) {
				t.Errorf("want %q, got %v: %s", want, err, text)
			}
		})
	}
}

// An argument names the folder to check, whatever the project holds.
func TestCheckWikiChecksTheFolderItIsGiven(t *testing.T) {
	script := shellSource(t, "scripts/check-wiki.sh")
	root := layouts[3].build(t) // both
	cmd := exec.Command("sh", script, filepath.Join(root, "docs", "trysm"))
	out, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(out), "check-wiki passed: 3 decisions") {
		t.Errorf("got %v: %s", err, out)
	}
}

// The table of what loads at startup has a row for the README of the wiki the session-start hook reads.
func TestStartupContextRowsTheReadmeOfTheFolderOfTheProject(t *testing.T) {
	script := shellSource(t, "scripts/startup-context.sh")
	for _, l := range layouts {
		t.Run(l.name, func(t *testing.T) {
			root := l.build(t)
			home := t.TempDir()
			plugin := t.TempDir()
			writeFile(t, filepath.Join(plugin, "rules.md"), "# Rules\n")
			cmd := exec.Command("sh", script, root)
			cmd.Env = []string{
				"PATH=" + os.Getenv("PATH"), "HOME=" + home, "CLAUDE_PLUGIN_ROOT=" + plugin,
				"CLAUDE_MANAGED_MD=" + filepath.Join(home, "managed.md"),
			}
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("%v: %s", err, out)
			}
			for _, folder := range []string{"docs/playbook", "docs/trysm"} {
				row := "| " + filepath.Join(root, folder, "README.md") + " | project | startup |"
				has := strings.Contains(string(out), row)
				switch {
				case folder == l.want && len(l.folders) > 0 && l.folders[folder] > 0 && !has:
					t.Errorf("no row for %s:\n%s", folder, out)
				case folder != l.want && has:
					t.Errorf("a row for %s, which the project does not read:\n%s", folder, out)
				}
			}
		})
	}
}

// The scripts and the helper of the hooks are shell for sh: shellcheck, where this host has it, reads
// them as POSIX shell, at the level of warnings: the notes (SC2015) are on what the copy holds as it came.
func TestTheShellLayerPassesShellcheck(t *testing.T) {
	path, err := exec.LookPath("shellcheck")
	if err != nil {
		t.Skip("shellcheck is not installed")
	}
	var files []string
	for _, pattern := range []string{"shell/scripts/*.sh", "shell/hooks/*.sh"} {
		found, err := filepath.Glob(pattern)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, found...)
	}
	if len(files) == 0 {
		t.Fatal("no shell files found")
	}
	out, err := exec.Command(path, append([]string{"-s", "sh", "-x", "-P", "SCRIPTDIR", "--severity=warning"}, files...)...).CombinedOutput()
	if err != nil {
		t.Errorf("shellcheck: %v\n%s", err, out)
	}
}
