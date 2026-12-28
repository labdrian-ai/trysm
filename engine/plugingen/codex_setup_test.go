package plugingen_test

// scripts/codex-setup.sh of the plugin for Codex, which installs, updates and removes in the Codex home the
// agents and the command rules a plugin of Codex cannot carry (trysm-codex-22). It runs here against folders of
// the test, with a plugin whose files under setup/ the test chooses.

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

const (
	setupBuilder = "agents/trysm-builder.toml"
	setupOld     = "agents/trysm-old.toml"
	setupRules   = "rules/trysm.rules"
	setupRecord  = "trysm-setup.sha256"
)

// setupInstall is a plugin and a Codex home of the test, both in folders with spaces in their path.
type setupInstall struct {
	t                *testing.T
	root, home, user string
}

func newSetupInstall(t *testing.T) *setupInstall {
	t.Helper()
	tmp := filepath.Join(t.TempDir(), "with a space")
	s := &setupInstall{t: t, root: filepath.Join(tmp, "the plugin"), home: filepath.Join(tmp, "codex home"), user: filepath.Join(tmp, "a home")}
	writeFile(t, filepath.Join(s.root, "scripts", "codex-setup.sh"), string(codexPlanned(t)["scripts/codex-setup.sh"].Content))
	s.ship(setupBuilder, "builder one\n")
	s.ship(setupOld, "old one\n")
	s.ship(setupRules, "rules one\n")
	if err := os.MkdirAll(s.home, 0o755); err != nil {
		t.Fatal(err)
	}
	return s
}

// ship writes a file of the plugin's setup/.
func (s *setupInstall) ship(rel, content string) {
	s.t.Helper()
	writeFile(s.t, filepath.Join(s.root, "setup", filepath.FromSlash(rel)), content)
}

// put writes a file of the Codex home.
func (s *setupInstall) put(rel, content string) {
	s.t.Helper()
	writeFile(s.t, filepath.Join(s.home, filepath.FromSlash(rel)), content)
}

// run runs the script with args; env replaces the variables it names.
func (s *setupInstall) run(env []string, args ...string) (string, int) {
	s.t.Helper()
	cmd := exec.Command("sh", append([]string{filepath.Join(s.root, "scripts", "codex-setup.sh")}, args...)...)
	cmd.Dir = s.t.TempDir()
	cmd.Env = append([]string{"PATH=" + os.Getenv("PATH"), "HOME=" + s.user, "CODEX_HOME=" + s.home}, env...)
	out, err := cmd.CombinedOutput()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		s.t.Fatal(err)
	}
	return string(out), cmd.ProcessState.ExitCode()
}

func (s *setupInstall) ok(verb string) string {
	s.t.Helper()
	out, code := s.run(nil, verb)
	if code != 0 {
		s.t.Fatalf("%s: exit %d: %s", verb, code, out)
	}
	return out
}

// tree is every entry of the Codex home but its folders, as path to content, a link to "-> target".
func (s *setupInstall) tree() map[string]string {
	s.t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(s.home, func(p string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		rel, err := filepath.Rel(s.home, p)
		if err != nil {
			return err
		}
		if entry.Type()&fs.ModeSymlink != 0 {
			target, err := os.Readlink(p)
			out[filepath.ToSlash(rel)] = "-> " + target
			return err
		}
		content, err := os.ReadFile(p)
		out[filepath.ToSlash(rel)] = string(content)
		return err
	})
	if err != nil {
		s.t.Fatal(err)
	}
	return out
}

// record is what the record of files should hold for these contents.
func record(files map[string]string) string {
	var lines []string
	for rel, content := range files {
		lines = append(lines, fmt.Sprintf("%x  %s\n", sha256.Sum256([]byte(content)), rel))
	}
	slices.SortFunc(lines, func(a, b string) int { return strings.Compare(a[66:], b[66:]) })
	return strings.Join(lines, "")
}

// installed is the Codex home after the first install.
func installed() map[string]string {
	files := map[string]string{setupBuilder: "builder one\n", setupOld: "old one\n", setupRules: "rules one\n"}
	all := map[string]string{setupRecord: record(files)}
	for rel, content := range files {
		all[rel] = content
	}
	return all
}

func (s *setupInstall) wantTree(want map[string]string) {
	s.t.Helper()
	got := s.tree()
	for rel, content := range want {
		if have, ok := got[rel]; !ok || have != content {
			s.t.Errorf("%s = %q (there: %v), want %q", rel, have, ok, content)
		}
	}
	for rel := range got {
		if _, ok := want[rel]; !ok {
			s.t.Errorf("%s is there, and should not be: %q", rel, got[rel])
		}
	}
}

func wantOutput(t *testing.T, out string, parts ...string) {
	t.Helper()
	for _, part := range parts {
		if !strings.Contains(out, part) {
			t.Errorf("the output does not say %q: %s", part, out)
		}
	}
}

func TestCodexSetupInstallsAndASecondRunChangesNothing(t *testing.T) {
	s := newSetupInstall(t)
	out := s.ok("install")
	wantOutput(t, out, "written "+setupBuilder, "written "+setupOld, "written "+setupRules, "new Codex session")
	s.wantTree(installed())

	// Old times, so that any write of the second run shows.
	past := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	for rel := range installed() {
		if err := os.Chtimes(filepath.Join(s.home, rel), past, past); err != nil {
			t.Fatal(err)
		}
	}
	out = s.ok("install")

	s.wantTree(installed())
	for rel := range installed() {
		info, err := os.Stat(filepath.Join(s.home, rel))
		if err != nil || !info.ModTime().Equal(past) {
			t.Errorf("%s was written again: %v, %v", rel, info.ModTime(), err)
		}
	}
	if strings.Contains(out, "written") || strings.Contains(out, "new Codex session") {
		t.Errorf("the second run says it wrote: %s", out)
	}
}

func TestCodexSetupUpdatesTheFilesOfAnOlderPluginAndRemovesAnAgentNoLongerShipped(t *testing.T) {
	s := newSetupInstall(t)
	s.ok("install")
	s.ship(setupBuilder, "builder two\n")
	s.ship(setupRules, "rules two\n")
	if err := os.Remove(filepath.Join(s.root, "setup", setupOld)); err != nil {
		t.Fatal(err)
	}

	out := s.ok("install")

	wantOutput(t, out, "written "+setupBuilder, "written "+setupRules, "removed "+setupOld)
	s.wantTree(map[string]string{setupBuilder: "builder two\n", setupRules: "rules two\n",
		setupRecord: record(map[string]string{setupBuilder: "builder two\n", setupRules: "rules two\n"})})
}

func TestCodexSetupLeavesWhatIsNotItsOwnNamesItAndDoesTheRest(t *testing.T) {
	outside := "the target of the link\n"
	for name, c := range map[string]struct {
		change func(s *setupInstall, target string)
		first  bool // the setup ran before the change
		want   string
	}{
		"a file changed by hand": {first: true, want: "changed by hand", change: func(s *setupInstall, _ string) {
			s.put(setupBuilder, "mine\n")
		}},
		"a file the setup did not write": {want: "not written by the setup", change: func(s *setupInstall, _ string) {
			s.put(setupBuilder, "mine\n")
		}},
		"a symbolic link": {want: "symbolic link", change: func(s *setupInstall, target string) {
			s.put("agents/keep", "")
			if err := os.Symlink(target, filepath.Join(s.home, setupBuilder)); err != nil {
				s.t.Fatal(err)
			}
		}},
	} {
		t.Run(name, func(t *testing.T) {
			s := newSetupInstall(t)
			target := filepath.Join(s.user, "target")
			writeFile(t, target, outside)
			if c.first {
				s.ok("install")
			}
			c.change(s, target)
			left := s.tree()[setupBuilder]
			s.ship(setupRules, "rules two\n")

			// The second of these runs has to see the file as the first did.
			for run := 0; run < 2; run++ {
				out, code := s.run(nil, "install")
				if code != 1 {
					t.Errorf("exit %d, want 1: %s", code, out)
				}
				wantOutput(t, out, "left "+setupBuilder, c.want)
				got := s.tree()
				if got[setupBuilder] != left || got[setupRules] != "rules two\n" || got[setupOld] != "old one\n" {
					t.Errorf("the Codex home holds %q, want %s left as %q and the others written", got, setupBuilder, left)
				}
				if content, err := os.ReadFile(target); err != nil || string(content) != outside {
					t.Errorf("the target of the link holds %q, %v", content, err)
				}
			}
		})
	}
}

func TestCodexSetupAdoptsAFileEqualToThePlugins(t *testing.T) {
	s := newSetupInstall(t)
	s.put(setupBuilder, "builder one\n")

	s.ok("install")

	s.wantTree(installed())
}

func TestCodexSetupRemoveDeletesItsFilesAndKeepsEveryOther(t *testing.T) {
	s := newSetupInstall(t)
	others := map[string]string{"agents/mine.toml": "a\n", "agents/trysm-mine.toml": "b\n", "rules/default.rules": "c\n", "config.toml": "d\n"}
	for rel, content := range others {
		s.put(rel, content)
	}
	s.ok("install")

	out := s.ok("remove")

	wantOutput(t, out, "removed "+setupBuilder, "removed "+setupRules)
	s.wantTree(others)
}

func TestCodexSetupRemoveLeavesARecordedFileChangedByHandAndNamesIt(t *testing.T) {
	s := newSetupInstall(t)
	s.ok("install")
	s.put(setupBuilder, "mine\n")

	out, code := s.run(nil, "remove")

	if code != 1 {
		t.Errorf("exit %d, want 1: %s", code, out)
	}
	wantOutput(t, out, "left "+setupBuilder, "changed by hand")
	s.wantTree(map[string]string{setupBuilder: "mine\n"})
}

// The record is a file anyone may have written: it never makes the script touch another path.
func TestCodexSetupActsOnNoOtherPathOfTheRecord(t *testing.T) {
	for _, verb := range []string{"install", "remove"} {
		t.Run(verb, func(t *testing.T) {
			s := newSetupInstall(t)
			victim := "precious\n"
			outside := filepath.Join(filepath.Dir(s.home), "victim")
			writeFile(t, outside, victim)
			paths := []string{"../victim", "agents/trysm-x.toml/../../../victim", "agents/trysm-../../victim",
				outside, "config.toml", "agents/mine.toml", "rules/other.rules", "agents/trysm-a b.toml"}
			inside := map[string]string{"config.toml": victim, "agents/mine.toml": victim, "rules/other.rules": victim,
				"agents/trysm-a b.toml": victim}
			for rel, content := range inside {
				s.put(rel, content)
			}
			var lines strings.Builder
			for _, path := range paths {
				fmt.Fprintf(&lines, "%x  %s\n", sha256.Sum256([]byte(victim)), path)
			}
			s.put(setupRecord, lines.String())

			s.ok(verb)

			if content, err := os.ReadFile(outside); err != nil || string(content) != victim {
				t.Errorf("the file outside the Codex home holds %q, %v", content, err)
			}
			got := s.tree()
			for rel := range inside {
				if got[rel] != victim {
					t.Errorf("%s holds %q", rel, got[rel])
				}
			}
			if strings.Contains(got[setupRecord], "victim") || strings.Contains(got[setupRecord], "mine") {
				t.Errorf("the record keeps a path that is not one of the setup: %q", got[setupRecord])
			}
		})
	}
}

// stub puts first on PATH a program that runs body, in which "$real" is the program it stands for.
func (s *setupInstall) stub(program, body string) []string {
	s.t.Helper()
	real, err := exec.LookPath(program)
	if err != nil {
		s.t.Fatal(err)
	}
	dir := s.t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, program), []byte("#!/bin/sh\nreal='"+real+"'\n"+body), 0o755); err != nil {
		s.t.Fatal(err)
	}
	return []string{"PATH=" + dir + string(os.PathListSeparator) + os.Getenv("PATH")}
}

func TestCodexSetupAFailedWriteLeavesTheOldFileWholeAndIsNotRecorded(t *testing.T) {
	for name, c := range map[string]struct{ program, body string }{
		// The rules are copied and renamed last of the three, and hold the word two.
		"a copy cut short": {"cat", "text=$(\"$real\" \"$@\"); case $text in *'rules two'*) printf half; exit 1 ;; esac\nprintf '%s\\n' \"$text\"\n"},
		"a rename":         {"mv", "for last; do :; done; case $last in */rules/trysm.rules) exit 1 ;; esac\nexec \"$real\" \"$@\"\n"},
	} {
		t.Run(name, func(t *testing.T) {
			s := newSetupInstall(t)
			s.ok("install")
			s.ship(setupBuilder, "builder two\n")
			s.ship(setupRules, "rules two\n")

			out, code := s.run(s.stub(c.program, c.body), "install")

			if code != 1 {
				t.Errorf("exit %d, want 1: %s", code, out)
			}
			wantOutput(t, out, "failed "+setupRules)
			// No temporary file stays, the old rules are whole, and the record holds their old hash.
			s.wantTree(map[string]string{setupBuilder: "builder two\n", setupOld: "old one\n", setupRules: "rules one\n",
				setupRecord: record(map[string]string{setupBuilder: "builder two\n", setupOld: "old one\n", setupRules: "rules one\n"})})
		})
	}
}

func TestCodexSetupAFirstWriteThatFailsIsNotRecorded(t *testing.T) {
	s := newSetupInstall(t)
	s.put("agents", "a file where the folder goes\n")

	out, code := s.run(nil, "install")

	if code != 1 {
		t.Errorf("exit %d, want 1: %s", code, out)
	}
	wantOutput(t, out, "failed "+setupBuilder, "failed "+setupOld)
	s.wantTree(map[string]string{"agents": "a file where the folder goes\n", setupRules: "rules one\n",
		setupRecord: record(map[string]string{setupRules: "rules one\n"})})
}

func TestCodexSetupARunCutBetweenARenameAndTheRecordIsHealedByTheNext(t *testing.T) {
	s := newSetupInstall(t)
	s.ok("install")
	s.ship(setupBuilder, "builder two\n")
	s.ship(setupRules, "rules two\n")
	cut := s.stub("mv", "\"$real\" \"$@\"\nfor last; do :; done; case $last in */agents/trysm-builder.toml) kill -9 $PPID ;; esac\n")
	if _, code := s.run(cut, "install"); code == 0 {
		t.Fatal("the run was not cut")
	}
	if got := s.tree(); got[setupBuilder] != "builder two\n" || got[setupRules] != "rules one\n" || got[setupRecord] != installed()[setupRecord] {
		t.Fatalf("the cut left %q", got)
	}

	s.ok("install")

	s.wantTree(map[string]string{setupBuilder: "builder two\n", setupOld: "old one\n", setupRules: "rules two\n",
		setupRecord: record(map[string]string{setupBuilder: "builder two\n", setupOld: "old one\n", setupRules: "rules two\n"})})
}

// Removing after a cut run deletes what that run wrote, which is the plugin's own file at a recorded path.
func TestCodexSetupRemoveTakesAFileEqualToThePluginsAtARecordedPath(t *testing.T) {
	s := newSetupInstall(t)
	s.ok("install")
	s.ship(setupBuilder, "builder two\n")
	s.put(setupBuilder, "builder two\n")

	s.ok("remove")

	s.wantTree(map[string]string{})
}

func TestCodexSetupStatusWritesNothingAndSaysWhatInstallWouldDo(t *testing.T) {
	s := newSetupInstall(t)
	out := s.ok("status")
	wantOutput(t, out, s.home, setupBuilder+": not installed", setupRules+": not installed")
	s.wantTree(map[string]string{})

	s.ok("install")
	s.ship(setupBuilder, "builder two\n")
	s.put(setupRules, "mine\n")
	if err := os.Remove(filepath.Join(s.root, "setup", setupOld)); err != nil {
		t.Fatal(err)
	}
	before := s.tree()

	out = s.ok("status")

	wantOutput(t, out, setupBuilder+": of another version of the plugin", setupRules+": left: changed by hand",
		setupOld+": no longer shipped")
	s.wantTree(before)
}

func TestCodexSetupAUsageErrorWritesNothing(t *testing.T) {
	s := newSetupInstall(t)
	for _, args := range [][]string{nil, {"update"}, {"install", "now"}, {""}} {
		out, code := s.run(nil, args...)
		if code != 2 {
			t.Errorf("%q: exit %d, want 2: %s", args, code, out)
		}
		wantOutput(t, out, "usage: codex-setup.sh status|install|remove")
	}
	s.wantTree(map[string]string{})
}

func TestCodexSetupUsesTheCodexFolderOfHomeAndRefusesOneThatIsNotThere(t *testing.T) {
	s := newSetupInstall(t)
	out, code := s.run([]string{"CODEX_HOME="}, "install")
	if code != 1 || !strings.Contains(out, filepath.Join(s.user, ".codex")) {
		t.Errorf("with no Codex home: exit %d: %s", code, out)
	}
	if _, err := os.Stat(s.user); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("it made %s: %v", s.user, err)
	}

	writeFile(t, filepath.Join(s.user, ".codex", "config.toml"), "")
	if out, code := s.run([]string{"CODEX_HOME="}, "install"); code != 0 {
		t.Fatalf("exit %d: %s", code, out)
	}
	if content, err := os.ReadFile(filepath.Join(s.user, ".codex", setupRules)); err != nil || string(content) != "rules one\n" {
		t.Errorf("~/.codex/%s = %q, %v", setupRules, content, err)
	}
}

// A plugin that lost its files would otherwise have the setup remove everything it wrote as no longer shipped.
func TestCodexSetupDoesNothingForAPluginWithoutItsFiles(t *testing.T) {
	s := newSetupInstall(t)
	s.ok("install")
	for name, lose := range map[string]func(){
		"no rules": func() { s.ship(setupRules, "") },
		"no setup at all": func() {
			if err := os.RemoveAll(filepath.Join(s.root, "setup")); err != nil {
				t.Fatal(err)
			}
		},
	} {
		lose()
		out, code := s.run(nil, "install")
		if code != 1 {
			t.Errorf("%s: exit %d, want 1: %s", name, code, out)
		}
		s.wantTree(installed())
	}
}

// The script installs what the generator writes, whole.
func TestCodexSetupInstallsTheFilesOfTheGeneratedPlugin(t *testing.T) {
	s := newSetupInstall(t)
	if err := os.RemoveAll(filepath.Join(s.root, "setup")); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{}
	for path, f := range codexPlanned(t) {
		if rel, ok := strings.CutPrefix(path, "setup/"); ok {
			s.ship(rel, string(f.Content))
			want[rel] = string(f.Content)
		}
	}
	if len(want) != 6 {
		t.Fatalf("setup/ holds %d files, want the rules and 5 agents", len(want))
	}
	all := map[string]string{setupRecord: record(want)}
	for rel, content := range want {
		all[rel] = content
	}

	s.ok("install")

	s.wantTree(all)
}

// The skill runs the script, writes only after a yes, and says what a user of Codex has to know (trysm-codex-22).
func TestTheSkillCodexSetupRunsTheScriptAndWaitsForAYes(t *testing.T) {
	skill, ok := codexPlanned(t)["skills/codex-setup/SKILL.md"]
	if !ok {
		t.Fatal("the plugin for Codex has no skill codex-setup")
	}
	text := string(skill.Content)
	for _, want := range []string{
		"name: codex-setup\n",
		"`<plugin>` stands for the folder of the trysm plugin",
		"sh \"<plugin>/scripts/codex-setup.sh\" status",
		"sh \"<plugin>/scripts/codex-setup.sh\" install",
		"sh \"<plugin>/scripts/codex-setup.sh\" remove",
		"A request to install, update or remove is not that yes",
		"`sandbox_permissions: \"require_escalated\"`",
		"`justification`",
		"give the user the command",
		"move it away",
		"new session",
		"after each update of the plugin",
		"before the plugin is uninstalled",
		"denies each delivery",
		"Never write, edit or delete those files by hand",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the skill does not say %q", want)
		}
	}
	if _, ok := planned(t)["skills/codex-setup/SKILL.md"]; ok {
		t.Error("the plugin of the other program ships the skill")
	}
}

// A file that cannot be read is not judged equal to anything: it is left, and the others are done.
func TestCodexSetupLeavesAFileItCannotReadAndDoesTheRest(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root reads any file")
	}
	s := newSetupInstall(t)
	s.ok("install")
	if err := os.Chmod(filepath.Join(s.home, setupBuilder), 0); err != nil {
		t.Fatal(err)
	}
	s.ship(setupRules, "rules two\n")

	out, code := s.run(nil, "install")

	if code != 1 {
		t.Errorf("exit %d, want 1: %s", code, out)
	}
	wantOutput(t, out, "left "+setupBuilder, "written "+setupRules)
}

// A file equal to the plugin's that the record does not name is told apart, so that install is run to record it.
func TestCodexSetupStatusTellsAFileThatIsNotRecorded(t *testing.T) {
	s := newSetupInstall(t)
	s.put(setupBuilder, "builder one\n")
	s.put(setupRules, "rules one\n")

	wantOutput(t, s.ok("status"), setupBuilder+": as the plugin has it, not recorded; install records it, remove leaves it\n")

	s.ok("install")
	wantOutput(t, s.ok("status"), setupBuilder+": installed, as the plugin has it; remove deletes it\n")

	// A record that holds an older hash of the file, as a cut run leaves it.
	s.ship(setupRules, "rules two\n")
	s.put(setupRules, "rules two\n")
	wantOutput(t, s.ok("status"), setupRules+": as the plugin has it, its record is old; install records it, remove deletes it\n")
}

// Ownership is the record, so remove keeps such a file, and says so and what to do.
func TestCodexSetupRemoveNamesAFileThatIsNotRecorded(t *testing.T) {
	s := newSetupInstall(t)
	s.put(setupBuilder, "builder one\n")
	s.put(setupRules, "rules one\n")
	s.put(setupOld, "mine\n")

	out, code := s.run(nil, "remove")

	if code != 1 {
		t.Errorf("exit %d, want 1: %s", code, out)
	}
	for _, rel := range []string{setupBuilder, setupRules} {
		wantOutput(t, out, "left "+rel+": as the plugin has it, but not recorded: run install, which records it, then remove\n")
	}
	// A file of the user under a name of the setup is not spoken of.
	if strings.Contains(out, setupOld) {
		t.Errorf("remove names the user's file: %s", out)
	}
	s.wantTree(map[string]string{setupBuilder: "builder one\n", setupRules: "rules one\n", setupOld: "mine\n"})

	if _, code := s.run(nil, "install"); code != 1 {
		t.Errorf("install: exit %d, want 1 for the user's file", code)
	}
	s.ok("remove")
	s.wantTree(map[string]string{setupOld: "mine\n"})
}

// A tool that is there and fails never loses the record, nor ends a run well that did not do its work.
func TestCodexSetupAToolThatFailsNeverLosesTheRecordNorPassesForDone(t *testing.T) {
	after := map[string]map[string]string{
		"install": {setupBuilder: "builder two\n", setupOld: "old one\n", setupRules: "rules one\n",
			setupRecord: record(map[string]string{setupBuilder: "builder two\n", setupOld: "old one\n", setupRules: "rules one\n"})},
		"remove": {},
	}
	for _, tool := range []string{"awk", "sort", "cut", "cmp", "sha256sum"} {
		for verb, done := range after {
			t.Run(tool+" "+verb, func(t *testing.T) {
				s := newSetupInstall(t)
				s.ok("install")
				s.ship(setupBuilder, "builder two\n")
				before := s.tree()

				out, code := s.run(s.stub(tool, "exit 2\n"), verb)

				if code == 0 {
					s.wantTree(done)
				} else {
					s.wantTree(before)
				}
				// Only the hash has no substitute.
				if (code != 0) != (tool == "sha256sum") {
					t.Errorf("exit %d: %s", code, out)
				}
			})
		}
	}
}

// The skill holds for a removal as for an install (reviews of U5b).
func TestTheSkillCodexSetupHoldsForARemoval(t *testing.T) {
	text := string(codexPlanned(t)["skills/codex-setup/SKILL.md"].Content)
	for _, want := range []string{
		"`CODEX_HOME=\"<Codex home>\" sh \"<plugin>/scripts/codex-setup.sh\" install`",
		"`CODEX_HOME=\"<Codex home>\" sh \"<plugin>/scripts/codex-setup.sh\" remove`",
		"For an install or an update, list the files a line says `install` writes, updates, removes or records",
		"For a removal, list the files a line says `remove deletes`, and those it says `remove leaves`",
		"run `install` before `remove`",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the skill does not say %q", want)
		}
	}
	if strings.Contains(text, "With nothing to write") {
		t.Error("the skill stops a removal that has nothing to write")
	}
}
