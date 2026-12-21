package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/labdrian-ai/labdrian-sdd-overlay/telemetry"
)

// unitFixture builds a log root with two sessions and a repository with the
// folders of two works, and replaces the git reader with a history in which
// alpha closed U1 at 10:00 and U2 and U3 at 12:00 of 2026-12-10.
func unitFixture(t *testing.T) (root, repo string) {
	t.Helper()
	root, repo = t.TempDir(), t.TempDir()
	for _, work := range []string{"alpha", "beta"} {
		if err := os.MkdirAll(filepath.Join(repo, "docs", "play"+"book", "works", work), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	line := func(id, when, branch, tool string, input int) string {
		block := `{"type":"text","text":"PRIVATE_SENTINEL"}`
		if tool != "" {
			block = `{"type":"tool_use","id":"` + id + `","name":"` + tool + `","input":{"q":"PRIVATE_SENTINEL"}}`
		}
		return `{"type":"assistant","sessionId":"s1","gitBranch":"` + branch + `","timestamp":"` + when + `","message":{"id":"` + id + `","model":"m","content":[` + block + `],"usage":{"input_tokens":` + strings.Repeat("1", 1) + `,"cache_read_input_tokens":` + itoa(input) + `,"output_tokens":2}}}` + "\n"
	}
	log := line("a", "2026-12-10T08:00:00Z", "feat/alpha-u1", "AskUserQuestion", 1000) +
		line("b", "2026-12-10T09:00:00Z", "feat/alpha-u1", "Bash", 2000) +
		line("c", "2026-12-10T11:00:00Z", "feat/alpha", "", 4000) +
		line("d", "2026-12-10T13:00:00Z", "main", "", 8000) +
		line("e", "2026-12-12T00:00:00Z", "main", "", 16000)
	if err := os.MkdirAll(filepath.Join(root, "-home-x-repo"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "-home-x-repo", "s1.jsonl"), []byte(log), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "-home-x-other"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "-home-x-other", "s2.jsonl"), []byte(line("z", "2026-12-10T09:30:00Z", "main", "", 99999)), 0o600); err != nil {
		t.Fatal(err)
	}
	at := func(s string) time.Time { v, _ := time.Parse(time.RFC3339, s); return v }
	h := telemetry.SpecHistory{
		Started: map[string]telemetry.SpecCommit{"alpha": {Hash: "s0", At: at("2026-12-10T07:00:00Z")}},
		Closed: []telemetry.UnitClose{
			{Work: "alpha", Unit: "U1", SpecCommit: telemetry.SpecCommit{Hash: "c1", At: at("2026-12-10T10:00:00Z")}},
			{Work: "alpha", Unit: "U2", SpecCommit: telemetry.SpecCommit{Hash: "c2", At: at("2026-12-10T12:00:00Z")}},
			{Work: "alpha", Unit: "U3", SpecCommit: telemetry.SpecCommit{Hash: "c2", At: at("2026-12-10T12:00:00Z")}},
		},
	}
	old := readSpecHistory
	readSpecHistory = func(string) (telemetry.SpecHistory, error) { return h, nil }
	t.Cleanup(func() { readSpecHistory = old })
	return root, repo
}

func itoa(n int) string { b, _ := json.Marshal(n); return string(b) }

func TestUnitsHuman(t *testing.T) {
	root, repo := unitFixture(t)
	code, out, errText := invoke(t, "units", "--claude-root", root, "--repo", repo, "--project", "repo", "--since", "2026-12-10")
	if code != 0 || !strings.HasSuffix(errText, "units: calls=5 of 6 windows=2 closed=3 works=2\n") {
		t.Fatalf("code=%d stderr=%q", code, errText)
	}
	for _, want := range []string{
		"alpha U1 2026-12-10 2 3k 3k 1 0% 1 yes", // a and b, a question among them
		"alpha U2,U3 2026-12-10 1 4k 2k 0 0% 1",  // c holds 4k; two units share it
		"outside every window 2 24k",             // d and e
		"Units closed: 3 (3 inside a session, 0 outside)",
		"Sessions: 1 (closing 0, 1, 2, 3 or more units: 0, 0, 0, 1)",
		"Units closed per session: 3.00",
		"Context read per unit: 2.33k",
		"Questions per unit: 0.33",
	} {
		if !strings.Contains(squeeze(out), want) {
			t.Errorf("no %q in:\n%s", want, out)
		}
	}
	if strings.Contains(out, "PRIVATE_SENTINEL") {
		t.Fatal("the output holds conversation content")
	}
}

// squeeze makes runs of white space one space, so a test does not depend on the
// widths of the table.
func squeeze(s string) string { return strings.Join(strings.Fields(s), " ") }

func TestUnitsJSONIsTheReport(t *testing.T) {
	root, repo := unitFixture(t)
	code, out, _ := invoke(t, "units", "--claude-root", root, "--repo", repo, "--project", "repo", "--since", "2026-12-10", "--json")
	if code != 0 {
		t.Fatalf("code=%d", code)
	}
	var r telemetry.UnitReport
	if err := json.Unmarshal([]byte(out), &r); err != nil {
		t.Fatal(err)
	}
	if r.Units != 3 || r.Total.Calls != 5 || r.Outside.Calls != 2 || len(r.Rows) != 2 || r.Rows[0].Asks != 1 {
		t.Fatalf("%+v", r)
	}
	if strings.Contains(out, "PRIVATE_SENTINEL") {
		t.Fatal("the output holds conversation content")
	}
	// The same logs and history print the same bytes.
	_, again, _ := invoke(t, "units", "--claude-root", root, "--repo", repo, "--project", "repo", "--since", "2026-12-10", "--json")
	if again != out {
		t.Fatal("two runs over the same logs differ")
	}
}

func TestUnitsProjectsAndRootsRepeat(t *testing.T) {
	root, repo := unitFixture(t)
	code, out, _ := invoke(t, "units", "--claude-root", root, "--claude-root", root, "--repo", repo, "--project", "repo", "--project", "other", "--since", "2026-12-10", "--json")
	var r telemetry.UnitReport
	if code != 0 || json.Unmarshal([]byte(out), &r) != nil {
		t.Fatalf("code=%d", code)
	}
	// Two roots and two projects: both sessions, each read twice.
	if r.Total.Calls != 12 {
		t.Fatalf("total = %+v", r.Total)
	}
}

func TestUnitsRefusals(t *testing.T) {
	root, repo := unitFixture(t)
	for name, tc := range map[string]struct {
		args []string
		code int
	}{
		"a since that is not a day":  {[]string{"--since", "yesterday"}, 2},
		"a flag that does not exist": {[]string{"--bogus"}, 2},
		"an argument":                {[]string{"extra"}, 2},
		"no call of the project":     {[]string{"--project", "nothing-like-it"}, 1},
		"no works folder":            {[]string{"--repo", t.TempDir()}, 1},
		"a missing log root":         {[]string{"--claude-root", filepath.Join(root, "missing")}, 1},
	} {
		t.Run(name, func(t *testing.T) {
			args := append([]string{"units", "--claude-root", root, "--repo", repo}, tc.args...)
			if code, _, _ := invoke(t, args...); code != tc.code {
				t.Fatalf("code=%d, want %d", code, tc.code)
			}
		})
	}
	old := readSpecHistory
	defer func() { readSpecHistory = old }()
	readSpecHistory = func(string) (telemetry.SpecHistory, error) { return telemetry.SpecHistory{}, errors.New("git failed") }
	if code, _, errText := invoke(t, "units", "--claude-root", root, "--repo", repo); code != 1 || !strings.Contains(errText, "git failed") {
		t.Fatalf("code=%d stderr=%q", code, errText)
	}
}
