package shelltest

// .github/scripts/codex-checks.sh, which the job "Codex Plugin Checks" of ci.yml runs over the checks of the
// plugin for Codex (trysm-codex U6b1). It runs here over a folder of stub checks, so that no Codex is needed.

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/overlaytest"
)

// stubCheck says what it was given and leaves a file <name>.ran beside itself.
const stubCheck = `import pathlib, sys
me = pathlib.Path(__file__)
me.with_suffix('.ran').write_text(' '.join(sys.argv[1:]))
`

// codexChecks runs the script over a folder of the given files and returns that folder, what the script
// printed and its exit status.
func codexChecks(t *testing.T, files map[string]string) (dir, out string, exit int) {
	t.Helper()
	overlaytest.RequireBash(t)
	dir = t.TempDir()
	for name, content := range files {
		overlaytest.WriteTool(t, filepath.Join(dir, filepath.FromSlash(name)), content)
	}
	script := filepath.Join(overlaytest.RepoRoot(t), ".github", "scripts", "codex-checks.sh")
	cmd := exec.Command("bash", script, dir)
	cmd.Env = overlaytest.Env(t.TempDir(), "")
	raw, err := cmd.CombinedOutput()
	if cmd.ProcessState == nil {
		t.Fatalf("run %s: %v", script, err)
	}
	return dir, string(raw), cmd.ProcessState.ExitCode()
}

// ran is what the stub of name was given, and whether it ran.
func ran(dir, name string) (string, bool) {
	args, err := os.ReadFile(filepath.Join(dir, name+".ran"))
	return string(args), err == nil
}

func wantLines(t *testing.T, out string, lines ...string) {
	t.Helper()
	for _, line := range lines {
		if !strings.Contains("\n"+out, "\n"+line) {
			t.Errorf("no line that starts %q in:\n%s", line, out)
		}
	}
}

func TestCodexChecksRunsEveryCheckAndPasses(t *testing.T) {
	// More checks than the script runs at once.
	names := []string{"a", "b", "c", "d", "e", "f", "release"}
	files := map[string]string{}
	for _, name := range names {
		files[name+".py"] = stubCheck + "print('noise of a check that passed')\n"
	}

	dir, out, exit := codexChecks(t, files)

	if exit != 0 {
		t.Fatalf("exit %d, want 0:\n%s", exit, out)
	}
	for _, name := range names {
		want := ""
		if name == "release" {
			want = "release-test-3"
		}
		if args, ok := ran(dir, name); !ok || args != want {
			t.Errorf("%s.py: ran %v with %q, want it run with %q", name, ok, args, want)
		}
		wantLines(t, out, "PASS "+name+".py")
	}
	if strings.Contains(out, "noise of a check that passed") {
		t.Errorf("the output of a check that passed is shown:\n%s", out)
	}
}

func TestCodexChecksFailsWhenACheckFailsAndRunsTheOthers(t *testing.T) {
	dir, out, exit := codexChecks(t, map[string]string{
		"a.py": "import sys\nprint('what a printed')\nsys.exit('what went wrong')\n",
		"b.py": stubCheck,
		"c.py": stubCheck,
		"d.py": stubCheck,
		"e.py": stubCheck,
		"f.py": stubCheck,
	})

	if exit != 1 {
		t.Errorf("exit %d, want 1:\n%s", exit, out)
	}
	for _, name := range []string{"b", "c", "d", "e", "f"} {
		if _, ok := ran(dir, name); !ok {
			t.Errorf("%s.py did not run", name)
		}
		wantLines(t, out, "PASS "+name+".py")
	}
	wantLines(t, out, "FAIL a.py", "what a printed", "what went wrong")
}

// Only a check that is seen to pass counts as passed, whatever became of its log or of the shell that ran it.
func TestCodexChecksFailsWhenACheckLeavesNoLogOrItsShellDies(t *testing.T) {
	for name, broken := range map[string]string{
		"no log":     "import os, sys\nos.remove(os.readlink('/proc/self/fd/1'))\nsys.exit(1)\n",
		"shell dies": "import os, signal\nos.kill(os.getppid(), signal.SIGKILL)\n",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := os.Stat("/proc/self/fd/1"); err != nil {
				t.Skip("needs /proc")
			}
			files := map[string]string{"a.py": broken}
			others := []string{"b", "c", "d", "e", "f"}
			for _, other := range others {
				files[other+".py"] = stubCheck
			}

			dir, out, exit := codexChecks(t, files)

			if exit != 1 {
				t.Errorf("exit %d, want 1:\n%s", exit, out)
			}
			for _, other := range others {
				if _, ok := ran(dir, other); !ok {
					t.Errorf("%s.py did not run:\n%s", other, out)
				}
			}
			wantLines(t, out, "codex-checks: 5 of 6 checks passed")
		})
	}
}

func TestCodexChecksFailsOnAFileItDoesNotKnowHowToRun(t *testing.T) {
	for _, unknown := range []string{"new.sh", ".hidden", "folder/inside.py"} {
		t.Run(unknown, func(t *testing.T) {
			dir, out, exit := codexChecks(t, map[string]string{unknown: "exit 0\n", "b.py": stubCheck})

			if exit != 1 {
				t.Errorf("exit %d, want 1:\n%s", exit, out)
			}
			if _, ok := ran(dir, "b"); !ok {
				t.Errorf("b.py did not run:\n%s", out)
			}
			name, _, _ := strings.Cut(unknown, "/")
			wantLines(t, out, "PASS b.py", "FAIL "+name)
		})
	}
}

func TestCodexChecksFailsWhenThereIsNoCheck(t *testing.T) {
	_, out, exit := codexChecks(t, nil)

	if exit != 1 {
		t.Errorf("exit %d, want 1:\n%s", exit, out)
	}
	wantLines(t, out, "codex-checks: no check in ")
}
