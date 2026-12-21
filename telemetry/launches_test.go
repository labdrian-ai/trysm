package telemetry

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestParseCommitLog(t *testing.T) {
	log := recordSep + "aaa" + fieldSep + "2026-12-10T10:00:00+02:00" + fieldSep + "feat: one\n\nBody.\n\nRisk: 1,3\n" +
		recordSep + "bbb" + fieldSep + "2026-12-11T10:00:00Z" + fieldSep + "fix: two\n\nRisk: none\n" +
		recordSep + "ccc" + fieldSep + "2026-12-12T10:00:00Z" + fieldSep + "docs: three\n" +
		recordSep + "ddd" + fieldSep + "2026-12-13T10:00:00Z" + fieldSep + "fix: four\n\nRisk: none\nRisk: 2\n" +
		recordSep + "eee" + fieldSep + "not a time" + fieldSep + "x\n" + recordSep + "broken"
	got := ParseCommitLog([]byte(log))
	want := map[string]CommitInfo{
		"aaa": {At: at("2026-12-10T08:00:00Z"), RiskKind: "items"},
		"bbb": {At: at("2026-12-11T10:00:00Z"), RiskKind: "none"},
		"ccc": {At: at("2026-12-12T10:00:00Z")},
		"ddd": {At: at("2026-12-13T10:00:00Z"), RiskKind: "items"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v\nwant %+v", got, want)
	}
}

// launchResult writes a stored result of the head into feature.
func launchResult(t *testing.T, root, feature, head string, n int, rows []string, findings ...[2]string) {
	t.Helper()
	var list []map[string]string
	for _, f := range findings {
		list = append(list, map[string]string{"severity": f[0], "location": f[1], "claim": "never read"})
	}
	b, _ := json.Marshal(map[string]any{"version": "1", "binding": map[string]string{"head": head}, "rows": rows, "reply": map[string]any{"findings": list}})
	fixture(t, root, fmt.Sprintf("%s/%s-%d.json", feature, head[:12], n), string(b))
}

func TestReadLaunches(t *testing.T) {
	root := t.TempDir()
	h := func(c string) string { return strings.Repeat(c, 40) }
	// h1: a risk item, a main launch and a blind one. The blind launch reports
	// a WARNING in a file the main one also names, and a CRITICAL and a
	// SUGGESTION in files it does not.
	launchResult(t, root, "alpha", h("1"), 1, []string{"default"}, [2]string{"WARNING", "a.go:10"}, [2]string{"SUGGESTION", "b.go:3-4"})
	launchResult(t, root, "alpha", h("1"), 2, []string{riskLine}, [2]string{"WARNING", "a.go:99"}, [2]string{"CRITICAL", "c.go:1"}, [2]string{"SUGGESTION", "d.go:2"})
	// h2: a risk item and only a main launch.
	launchResult(t, root, "alpha", h("2"), 1, []string{"default"}, [2]string{"WARNING", "a.go:1"})
	// h3: Risk: none. h4: no trailer. h5: older than since. h6: not in history.
	launchResult(t, root, "beta", h("3"), 1, []string{"default"}, [2]string{"BLOCKER", "x.go:1"}, [2]string{"ODD", "y.go:1"})
	launchResult(t, root, "beta", h("4"), 1, []string{"default"})
	launchResult(t, root, "beta", h("5"), 1, []string{"default"}, [2]string{"WARNING", "z.go:1"})
	launchResult(t, root, "beta", h("6"), 1, []string{"default"})
	// Files that are not launches: a verdict, a sweep, a result with no head.
	fixture(t, root, "alpha/"+h("1")[:12]+"-3.verifier.json", `{"verdicts":[{"result":"reproduced"}]}`)
	fixture(t, root, "alpha/"+h("1")[:12]+"-4.sweep.json", `{"kind":"sweep"}`)
	fixture(t, root, "alpha/"+h("7")[:12]+"-1.json", `{"reply":{"findings":[{"severity":"WARNING"}]}}`)
	commits := map[string]CommitInfo{
		h("1"): {At: at("2026-12-10T10:00:00Z"), RiskKind: "items"},
		h("2"): {At: at("2026-12-09T10:00:00Z"), RiskKind: "items"},
		h("3"): {At: at("2026-12-11T10:00:00Z"), RiskKind: "none"},
		h("4"): {At: at("2026-12-12T10:00:00Z")},
		h("5"): {At: at("2026-11-01T10:00:00Z"), RiskKind: "items"},
	}
	r, err := ReadLaunches(root, commits, at("2026-12-09T00:00:00Z"))
	if err != nil {
		t.Fatal(err)
	}
	if r.Unknown != 1 || r.Before != 1 || r.Since != "2026-12-09" {
		t.Fatalf("unknown=%d before=%d since=%q", r.Unknown, r.Before, r.Since)
	}
	if len(r.Rows) != 2 || r.Rows[0].Head != h("2")[:12] || r.Rows[1].Head != h("1")[:12] {
		t.Fatalf("rows = %+v", r.Rows)
	}
	row := r.Rows[1]
	wantMain := SeverityCounts{"BLOCKER": 0, "CRITICAL": 0, "WARNING": 1, "SUGGESTION": 1}
	wantBlind := SeverityCounts{"BLOCKER": 0, "CRITICAL": 1, "WARNING": 1, "SUGGESTION": 1}
	wantOnly := SeverityCounts{"BLOCKER": 0, "CRITICAL": 1, "WARNING": 0, "SUGGESTION": 1}
	if row.Launches != 2 || row.Blind != 1 || row.Feature != "alpha" || row.Date != "2026-12-10" ||
		!reflect.DeepEqual(row.Main, wantMain) || !reflect.DeepEqual(row.BlindSev, wantBlind) || !reflect.DeepEqual(row.OnlyBlind, wantOnly) {
		t.Fatalf("row = %+v", row)
	}
	it := r.Items
	if it.Heads != 2 || it.Launches != 3 || it.WithBlind != 1 || it.Blind != 1 || it.HeadsOnlyBlind != 1 || it.HeadsOnlySev != 1 || it.OnlyBlind.total() != 2 {
		t.Fatalf("items = %+v", it)
	}
	if n := r.None; n.Heads != 1 || n.Main["BLOCKER"] != 1 || n.Main[otherKey] != 1 {
		t.Fatalf("none = %+v", n)
	}
	if n := r.NoTrailer; n.Heads != 1 || n.Launches != 1 || n.Main.total() != 0 {
		t.Fatalf("no trailer = %+v", n)
	}
	b, _ := r.JSON()
	if strings.Contains(string(b), "a.go") || strings.Contains(string(b), "never read") {
		t.Fatal("the report holds the text of a finding or its location")
	}
	again, _ := ReadLaunches(root, commits, at("2026-12-09T00:00:00Z"))
	if !reflect.DeepEqual(r, again) {
		t.Fatal("two reads of the same results differ")
	}
}

func TestReadLaunchesMissingRoot(t *testing.T) {
	if _, err := ReadLaunches(filepath.Join(t.TempDir(), "nope"), nil, time.Time{}); err == nil {
		t.Fatal("a results folder that does not exist must be an error")
	}
	if _, err := os.Stat(t.TempDir()); err != nil {
		t.Fatal(err)
	}
}

func TestLocationFile(t *testing.T) {
	for in, want := range map[string]string{"a/b.go:10": "a/b.go", " a/b.go:1-3 ": "a/b.go", "a/b.go": "a/b.go", "": ""} {
		if got := locationFile(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}
