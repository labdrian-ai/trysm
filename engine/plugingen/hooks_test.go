package plugingen_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// hookEnv is the environment a hook runs in here: the shell layer's sources as the plugin's root (they
// hold the same tree, which TestTheCommittedPluginIsUpToDate keeps equal), a home of its own, and none of
// the options or switches a session of the owner may hold.
func hookEnv(t *testing.T, project string) []string {
	t.Helper()
	root, err := filepath.Abs("shell")
	if err != nil {
		t.Fatal(err)
	}
	return []string{
		"PATH=" + os.Getenv("PATH"), "HOME=" + t.TempDir(), "CLAUDE_PLUGIN_ROOT=" + root,
		"CLAUDE_PROJECT_DIR=" + project,
	}
}

// runHook runs the hook script name with input on its stdin, in dir.
func runHook(t *testing.T, name, input, dir string, env []string) string {
	t.Helper()
	cmd := exec.Command("sh", shellSource(t, "hooks/"+name))
	cmd.Dir = dir
	cmd.Env = env
	cmd.Stdin = strings.NewReader(input)
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return string(out)
}

// gitInit makes root a git repository, with what it holds committed when commit is set.
func gitInit(t *testing.T, root string, commit bool) {
	t.Helper()
	steps := [][]string{{"init", "-q"}}
	if commit {
		steps = append(steps, []string{"add", "-A"}, []string{"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-qm", "init", "--allow-empty"})
	}
	for _, args := range steps {
		if out, err := exec.Command("git", append([]string{"-C", root}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
}

// The session-start hook prints the README of the wiki folder the project holds, and names that folder
// (trysm-standalone-3, -4, -9).
func TestSessionStartPrintsTheReadmeOfTheFolderOfTheProject(t *testing.T) {
	for _, l := range layouts {
		t.Run(l.name, func(t *testing.T) {
			root := l.build(t)
			out := runHook(t, "session-start.sh", "", root, hookEnv(t, root))
			for _, folder := range []string{"docs/playbook", "docs/trysm"} {
				header := "# The wiki: " + folder + "/README.md\n"
				printed := strings.Contains(out, header)
				switch {
				case folder == l.want && l.folders[folder] > 0 && !printed:
					t.Errorf("the hook did not print the README of %s:\n%s", folder, out)
				case (folder != l.want || l.folders[folder] == 0) && printed:
					t.Errorf("the hook printed the README of %s, which the project does not read:\n%s", folder, out)
				}
			}
		})
	}
}

// A README that does not fit the budget is named by its folder, so the message points at a file that exists.
func TestSessionStartNamesTheFolderOfAReadmeThatIsTooLong(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "docs", "trysm", "README.md"), strings.Repeat("x", 9500))
	out := runHook(t, "session-start.sh", "", root, hookEnv(t, root))
	if !strings.Contains(out, "\ndocs/trysm/README.md is over ") || strings.Contains(out, "docs/playbook/README.md") {
		t.Errorf("the hook did not name docs/trysm:\n%s", out)
	}
}

// The adoption hook asks for /trysm:audit where the wiki the project reads is missing or has no audit,
// and says nothing where it has one, in whichever folder it is.
func TestAdoptRecommendsTheAuditByTheFolderOfTheProject(t *testing.T) {
	for _, l := range layouts {
		t.Run(l.name, func(t *testing.T) {
			root := l.build(t)
			gitInit(t, root, false)
			out := runHook(t, "adopt.sh", "", root, hookEnv(t, root))
			want := "No trysm wiki: run /trysm:audit to adopt this project, or /trysm:define to start a new one."
			if l.folders[l.want] > 0 {
				want = "This trysm wiki has no audit yet: run /trysm:audit."
			}
			if !strings.Contains(out, `"systemMessage":"`+want+`"`) {
				t.Errorf("want %q, got %s", want, out)
			}
		})
	}
	for _, folder := range []string{"docs/playbook", "docs/trysm"} {
		t.Run("audited in "+folder, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, folder, "README.md"), "# W\n\nLast audit: 2026-12-20, after work a. Contradictions: 0, 0.\n")
			gitInit(t, root, false)
			if out := runHook(t, "adopt.sh", "", root, hookEnv(t, root)); out != "" {
				t.Errorf("an audited wiki got %s", out)
			}
		})
	}
}

// A commit is stopped by the check of the wiki the project reads and by no other: with both folders, the
// one that holds the README is checked, and a broken link in the other is not looked at.
func TestCommitCheckChecksTheFolderOfTheProject(t *testing.T) {
	for _, l := range layouts {
		t.Run(l.name, func(t *testing.T) {
			root := l.build(t)
			gitInit(t, root, true)
			input := `{"cwd":"` + root + `","tool_input":{"command":"git commit -m x"}}`
			env := hookEnv(t, root)
			if out := runHook(t, "commit-check.sh", input, root, env); out != "" {
				t.Fatalf("a clean wiki got %s", out)
			}
			for _, folder := range []string{"docs/playbook", "docs/trysm"} {
				readme := filepath.Join(root, folder, "README.md")
				if _, err := os.Stat(readme); err != nil {
					continue
				}
				broken, err := os.OpenFile(readme, os.O_APPEND|os.O_WRONLY, 0o644)
				if err != nil {
					t.Fatal(err)
				}
				if _, err := broken.WriteString("[x](gone.md)\n"); err != nil {
					t.Fatal(err)
				}
				broken.Close()
				out := runHook(t, "commit-check.sh", input, root, env)
				denied := strings.Contains(out, `"permissionDecision":"deny"`) && strings.Contains(out, "gone.md")
				if folder == l.want && !denied {
					t.Errorf("a broken link in %s, which the project reads, did not stop the commit: %q", folder, out)
				}
				if folder != l.want && out != "" {
					t.Errorf("a broken link in %s, which the project does not read, got %q", folder, out)
				}
				if err := exec.Command("git", "-C", root, "checkout", "--", folder).Run(); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}

// The suite of the hooks of andresfrei/playbook v5.11.5, with its names changed to trysm's, passes on the
// plugin the generator wrote: the hooks print what playbook's print, except the names (trysm-standalone-2).
func TestTheHooksPassTheSuiteTheyWereCopiedWith(t *testing.T) {
	repo, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("sh", filepath.Join("testdata", "hooks_test.sh"))
	// The suite sets its own home and unsets some options, but not every switch of a session: a PLAYBOOK_CAPTURE=off
	// in the runner's environment would fail its capture cases, and a GIT_DIR would send its commits elsewhere.
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "REPO_ROOT=" + repo, "PLUGIN_ROOT=" + filepath.Join(repo, "plugins", "trysm")}
	out, err := cmd.CombinedOutput()
	var failed []string
	for _, line := range strings.Split(string(out), "\n") {
		if strings.HasPrefix(line, "not ok") {
			failed = append(failed, line)
		}
	}
	if err != nil || len(failed) > 0 {
		t.Errorf("the suite failed (%v):\n%s", err, strings.Join(failed, "\n"))
	}
	if !strings.Contains(string(out), "\nok ") && !strings.HasPrefix(string(out), "ok ") {
		t.Errorf("the suite ran no case:\n%s", out)
	}
}

// Every script that a hook of hooks.json runs, and every file those scripts read from the plugin's root, is
// in the plugin: a hook that names a file the plugin lacks fails in a session, where nobody looks at it.
func TestTheScriptsTheHooksRunAndReadAreInThePlugin(t *testing.T) {
	files := planned(t)
	named := regexp.MustCompile(`\$\{CLAUDE_PLUGIN_ROOT\}/([A-Za-z0-9_./-]+)`)
	var texts []string
	texts = append(texts, string(files["hooks/hooks.json"].Content))
	for path, f := range files {
		if strings.HasPrefix(path, "hooks/") && strings.HasSuffix(path, ".sh") || strings.HasPrefix(path, "scripts/") {
			texts = append(texts, string(f.Content))
		}
	}
	for _, text := range texts {
		for _, m := range named.FindAllStringSubmatch(text, -1) {
			if _, ok := files[m[1]]; !ok {
				t.Errorf("a hook or script of the plugin reads %s, which the plugin lacks", m[1])
			}
		}
	}
}
