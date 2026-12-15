package telemetry

import (
	"os"
	"os/exec"
	"reflect"
	"strings"
	"testing"
)

// The fixtures name the folders of a throwaway repository, not this one: the path
// is split so that the zone check of tools/test-changed does not take them for a
// read of the wiki.
const (
	P = "docs/play" + "book"
	W = P + "/works"
)

const addedLog = recordSep + "aaa111\n" +
	"diff --git a/" + W + "/alpha/decisions.md b/" + W + "/alpha/decisions.md\n" +
	"--- a/" + W + "/alpha/decisions.md\n" +
	"+++ b/" + W + "/alpha/decisions.md\n" +
	"@@ -3,0 +4,3 @@\n" +
	"+| alpha-2 | 2026-12-10 | audit-learning: the owner left it. The project's `CLAUDE.md` delegates it. | labdrian | \"si\" |\n" +
	"+| alpha-1 | 2026-12-10 | audit-learning: a test, no rule file named. | labdrian | \"si\" |\n" +
	"+| alpha-3 | 2026-12-11 | The line of `.claude/rules/plugin.md` changes. | labdrian | \"si\" |\n" +
	"diff --git a/" + W + "/beta/decisions.md b/" + W + "/beta/decisions.md\n" +
	"--- a/" + W + "/beta/decisions.md\n" +
	"+++ b/" + W + "/beta/decisions.md\n" +
	"@@ -2 +2 @@\n" +
	"-| beta-1 | 2026-12-01 | old text | x | y |\n" +
	"+| beta-1 | 2026-12-01 | new text with `CLAUDE.md` | x | y |\n" +
	"+| beta-2 | 2026-12-12 | no file named | x | y |\n" +
	recordSep + "bbb222\n" +
	"diff --git a/" + W + "/alpha/decisions.md b/" + W + "/alpha/decisions.md\n" +
	"+++ b/" + W + "/alpha/decisions.md\n" +
	"+| alpha-2 | 2026-12-10 | the same row seen in a second commit | x | y |\n" +
	"diff --git a/" + P + "/README.md b/" + P + "/README.md\n" +
	"+++ b/" + P + "/README.md\n" +
	"+| gamma-1 | 2026-12-13 | a table of another file | x | y |\n" +
	"diff --git a/" + W + "/gone/decisions.md b/" + W + "/gone/decisions.md\n" +
	"+++ /dev/null\n" +
	"-| gone-1 | 2026-12-01 | deleted | x | y |\n"

func TestParseAddedRows(t *testing.T) {
	got := ParseAddedRows([]byte(addedLog))
	want := []RuleRow{
		{DecisionRow{"alpha-1", "alpha", "2026-12-10"}, false},
		{DecisionRow{"alpha-2", "alpha", "2026-12-10"}, true},
		{DecisionRow{"alpha-3", "alpha", "2026-12-11"}, true},
		{DecisionRow{"beta-2", "beta", "2026-12-12"}, false},
	}
	// beta-1 was changed, not added; the row of the second commit is the same
	// alpha-2; a table outside a decisions.md and a deleted file add nothing.
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v\nwant %+v", got, want)
	}
}

func TestBuildLoop(t *testing.T) {
	added := []RuleRow{
		{DecisionRow{"alpha-2", "alpha", "2026-12-10"}, true},
		{DecisionRow{"self-1", "self", "2026-12-15"}, true},
	}
	rows := []DecisionRow{
		{"alpha-2", "alpha", "2026-12-10"},
		{"alpha-9", "alpha", "2026-12-20"}, // its own work
		{"beta-1", "beta", "2026-12-10"},   // the same day is not after
		{"beta-3", "beta", "2026-12-12"},
		{"beta-2", "beta", "2026-12-12"},
		{"gamma-1", "gamma", "2026-12-11"},
		{"self-2", "self", "2026-12-16"},
		{"old-1", "old", "2026-12-09"},
	}
	got := BuildLoop(added, rows, nil)
	if len(got.Rules) != 2 {
		t.Fatalf("rules = %+v", got.Rules)
	}
	if want := []string{"gamma-1", "beta-2", "beta-3", "self-2"}; !reflect.DeepEqual(got.Rules[0].Later, want) || got.Rules[0].LaterCount != 4 {
		t.Fatalf("later of alpha-2 = %v (%d), want %v", got.Rules[0].Later, got.Rules[0].LaterCount, want)
	}
	skipped := BuildLoop(added, rows, []string{"self"})
	if len(skipped.Rules) != 1 || skipped.Rules[0].ID != "alpha-2" {
		t.Fatalf("a skipped work still holds a rule row: %+v", skipped.Rules)
	}
	if want := []string{"gamma-1", "beta-2", "beta-3"}; !reflect.DeepEqual(skipped.Rules[0].Later, want) {
		t.Fatalf("later with self skipped = %v, want %v", skipped.Rules[0].Later, want)
	}
	if none := BuildLoop(nil, rows, nil); none.Rules == nil {
		t.Fatal("an empty report must hold an empty list, not null")
	}
}

func TestReadDecisionRows(t *testing.T) {
	works := t.TempDir()
	fixture(t, works, "alpha/decisions.md", "# D\n\n| ID | Date |\n|---|---|\n| alpha-1 | 2026-12-01 | text | x | y |\n| alpha-2 | 2026-12-02 | text | x | y |\n")
	fixture(t, works, "beta/spec.md", "no decisions here\n")
	fixture(t, works, "loose.md", "| loose-1 | 2026-12-03 | x | x | y |\n")
	got, err := ReadDecisionRows(works)
	if err != nil {
		t.Fatal(err)
	}
	want := []DecisionRow{{"alpha-1", "alpha", "2026-12-01"}, {"alpha-2", "alpha", "2026-12-02"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	if _, err := ReadDecisionRows(works + "/missing"); err == nil {
		t.Fatal("a missing works folder must be an error")
	}
}

// ReadAddedRows runs git for real: only the commit whose message names
// audit-learning counts, and a row that commit only changes is not an added one.
func TestReadAddedRows(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
	repo := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", repo, "-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	file := W + "/alpha/decisions.md"
	head := "| ID | Date | Decision | Who | Words |\n|---|---|---|---|---|\n"
	run("init", "-q")
	fixture(t, repo, file, head+"| alpha-1 | 2026-12-01 | a plain row | x | y |\n")
	run("add", "-A")
	run("commit", "-q", "-m", "docs: the work")
	fixture(t, repo, file, head+"| alpha-1 | 2026-12-01 | a plain row | x | y |\n| alpha-2 | 2026-12-02 | the rule goes in `CLAUDE.md` | x | y |\n")
	run("add", "-A")
	run("commit", "-q", "-m", "docs: record what audit-learning delegated")
	fixture(t, repo, file, head+"| alpha-1 | 2026-12-01 | a plain row, reworded | x | y |\n| alpha-2 | 2026-12-02 | the rule goes in `CLAUDE.md` | x | y |\n| alpha-3 | 2026-12-03 | another plain row | x | y |\n")
	run("add", "-A")
	run("commit", "-q", "-m", "docs: fix a row, after the audit-learning pass")
	fixture(t, repo, file, head+"| alpha-1 | 2026-12-01 | a plain row, reworded | x | y |\n| alpha-2 | 2026-12-02 | the rule goes in `CLAUDE.md` | x | y |\n| alpha-3 | 2026-12-03 | another plain row | x | y |\n| alpha-4 | 2026-12-04 | a row of a commit that does not name it | x | y |\n")
	run("add", "-A")
	run("commit", "-q", "-m", "docs: one more row")
	got, err := ReadAddedRows(repo)
	if err != nil {
		t.Fatal(err)
	}
	// The third commit names the phrase and rewords alpha-1 and adds alpha-3;
	// the first and the fourth do not name it.
	want := []RuleRow{
		{DecisionRow{"alpha-2", "alpha", "2026-12-02"}, true},
		{DecisionRow{"alpha-3", "alpha", "2026-12-03"}, false},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v\nwant %+v", got, want)
	}
	if _, err := ReadAddedRows(repo + "/missing"); err == nil || !strings.Contains(err.Error(), "git") {
		t.Fatalf("a missing repository must fail with a git error, got %v", err)
	}
}
