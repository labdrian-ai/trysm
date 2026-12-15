package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/telemetry"
)

// loopRepo builds a repository folder with three works and replaces the git
// reader with two rows, one of them in the work to skip.
func loopRepo(t *testing.T) string {
	t.Helper()
	repo := t.TempDir()
	write := func(work, rows string) {
		dir := filepath.Join(repo, "docs", "playbook", "works", work)
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "decisions.md"), []byte("| ID | Date |\n|---|---|\n"+rows), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("audit", "| audit-1 | 2026-12-10 | audit-learning: SECRET TEXT `CLAUDE.md` | x | y |\n")
	write("later", "| later-1 | 2026-12-11 | text | x | y |\n| later-2 | 2026-12-10 | same day | x | y |\n")
	write("self", "| self-1 | 2026-12-15 | text | x | y |\n")
	old := readAddedRows
	readAddedRows = func(string) ([]telemetry.RuleRow, error) {
		return []telemetry.RuleRow{
			{DecisionRow: telemetry.DecisionRow{ID: "audit-1", Work: "audit", Date: "2026-12-10"}, NamesRuleFile: true},
			{DecisionRow: telemetry.DecisionRow{ID: "self-1", Work: "self", Date: "2026-12-15"}},
		}, nil
	}
	t.Cleanup(func() { readAddedRows = old })
	return repo
}

func TestLoopHuman(t *testing.T) {
	repo := loopRepo(t)
	code, out, errOut := invoke(t, "loop", "--repo", repo, "--skip-work", "self")
	if code != 0 || errOut != "loop: rule_rows=1 decision_rows=4\n" {
		t.Fatalf("code=%d stderr=%q", code, errOut)
	}
	want := "Rows added by a commit that names audit-learning\n" +
		"      Row   Work        Date  Names a rule file  Later rows\n" +
		"  audit-1  audit  2026-12-10                yes           1\n"
	if out != want {
		t.Fatalf("got\n%s\nwant\n%s", out, want)
	}
	if strings.Contains(out, "SECRET") {
		t.Fatal("the text of a row must never be printed")
	}
}

func TestLoopIDsAndSkip(t *testing.T) {
	repo := loopRepo(t)
	_, out, _ := invoke(t, "loop", "--repo", repo, "--ids")
	for _, want := range []string{"audit-1", "self-1", "later-1", "IDs"} {
		if !strings.Contains(out, want) {
			t.Fatalf("--ids output lacks %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "later-2") {
		t.Fatalf("a row of the same day is not after:\n%s", out)
	}
}

func TestLoopJSON(t *testing.T) {
	repo := loopRepo(t)
	code, out, _ := invoke(t, "loop", "--repo", repo, "--json", "--skip-work", "self")
	want := "{\n  \"rules\": [\n    {\n      \"id\": \"audit-1\",\n      \"work\": \"audit\",\n      \"date\": \"2026-12-10\",\n      \"names_rule_file\": true,\n      \"later_count\": 1,\n      \"later\": [\n        \"later-1\"\n      ]\n    }\n  ]\n}\n"
	if code != 0 || out != want {
		t.Fatalf("code=%d got\n%s\nwant\n%s", code, out, want)
	}
}

func TestLoopErrors(t *testing.T) {
	repo := loopRepo(t)
	if code, _, _ := invoke(t, "loop", "--repo", repo, "extra"); code != 2 {
		t.Fatalf("an argument must be a usage error, got %d", code)
	}
	if code, _, errOut := invoke(t, "loop", "--repo", filepath.Join(repo, "missing")); code != 1 || !strings.HasPrefix(errOut, "loop:") {
		t.Fatalf("a missing repository must fail, got %d %q", code, errOut)
	}
	readAddedRows = func(string) ([]telemetry.RuleRow, error) { return nil, errors.New("git failed") }
	if code, _, errOut := invoke(t, "loop", "--repo", repo); code != 1 || !strings.Contains(errOut, "git failed") {
		t.Fatalf("a git error must fail, got %d %q", code, errOut)
	}
}
