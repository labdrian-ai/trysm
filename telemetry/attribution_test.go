package telemetry

import (
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestAttribute(t *testing.T) {
	works := []string{"audit", "audit-2026-12-10", "telemetry", "trysm-cleanup", "trysm-launch"}
	for _, tc := range []struct{ branch, work, unit string }{
		{"feat/telemetry-u2", "telemetry", "telemetry-u2"},
		{"feat/trysm-cleanup-u10", "trysm-cleanup", "trysm-cleanup-u10"},
		{"docs/telemetry-define", "telemetry", ""}, // names a work, no unit
		{"docs/trysm-cleanup-close", "trysm-cleanup", ""},
		{"feat/telemetry-u2-fix", "telemetry", ""}, // only "-uN" ends a unit
		{"feat/telemetry-v2", "telemetry", ""},
		{"telemetry", "telemetry", ""}, // no slash: the whole name
		{"telemetry-u3", "telemetry", "telemetry-u3"},
		{"docs/audit-2026-12-10", "audit-2026-12-10", ""}, // the longest folder name wins
		{"docs/audit-2026-12-11", "audit", ""},
		{"feat/trysm-u6", "", ""},       // "trysm" is no folder
		{"feat/telemetryx-u2", "", ""},  // the name must end at a dash
		{"feat/a/telemetry-u2", "", ""}, // only the first slash is cut
		{"main", "", ""},
		{"HEAD", "", ""},
		{"", "", ""},
	} {
		if work, unit := attribute(tc.branch, works); work != tc.work || unit != tc.unit {
			t.Errorf("attribute(%q) = %q, %q; want %q, %q", tc.branch, work, unit, tc.work, tc.unit)
		}
	}
}

func TestReadWorks(t *testing.T) {
	root := t.TempDir()
	fixture(t, root, "b-work/spec.md", "x")
	fixture(t, root, "a-work/spec.md", "x")
	fixture(t, root, ".hidden/spec.md", "x")
	fixture(t, root, "README.md", "x")
	got, err := ReadWorks(root)
	if err != nil || !reflect.DeepEqual(got, []string{"a-work", "b-work"}) {
		t.Fatalf("ReadWorks = %v, %v", got, err)
	}
	if _, err := ReadWorks(filepath.Join(root, "missing")); !os.IsNotExist(err) {
		t.Fatalf("a missing folder must be an error, got %v", err)
	}
}

// call writes one assistant line with a branch; branch "" writes none.
func call(id, branch string, context int) string {
	b := ""
	if branch != "" {
		b = `"gitBranch":"` + branch + `",`
	}
	return `{"type":"assistant",` + b + `"timestamp":"` + stamp + `","message":{"id":"` + id + `","model":"m","usage":{"input_tokens":` + strconv.Itoa(context) + `}}}` + "\n"
}

// The join: a unit branch, a branch that names a work and no unit, a branch that
// names none, and a line with no branch at all.
func TestJoinBranchesToWorksAndUnits(t *testing.T) {
	root := t.TempDir()
	fixture(t, root, "p/s.jsonl",
		call("1", "feat/demo-u1", 100)+call("2", "feat/demo-u2", 200)+call("3", "docs/demo-define", 300)+
			call("4", "feat/other-u1", 400)+call("5", "main", 1000)+call("6", "", 2000))
	read := func(works []string) Report {
		var a Aggregator
		if works != nil {
			a.SetWorks(works)
		}
		if _, err := ReadClaude(root, a.Add); err != nil {
			t.Fatal(err)
		}
		return a.Report()
	}
	key := func(groups []Group) map[string]int64 {
		m := map[string]int64{}
		for _, g := range groups {
			m[g.Key] = g.ContextTokens
		}
		return m
	}
	r := read([]string{"demo", "other", "unused"})
	if got, want := key(r.ByBranch), map[string]int64{"feat/demo-u1": 100, "feat/demo-u2": 200, "docs/demo-define": 300, "feat/other-u1": 400, "main": 1000, "(none)": 2000}; !reflect.DeepEqual(got, want) {
		t.Errorf("by branch = %v", got)
	}
	if got, want := key(r.ByWork), map[string]int64{"demo": 600, "other": 400, "(none)": 3000}; !reflect.DeepEqual(got, want) {
		t.Errorf("by work = %v", got)
	}
	if got, want := key(r.ByUnit), map[string]int64{"demo-u1": 100, "demo-u2": 200, "other-u1": 400, "(none)": 3300}; !reflect.DeepEqual(got, want) {
		t.Errorf("by unit = %v", got)
	}
	at := r.Attribution
	if at == nil || at.Works != 3 || at.Units != 3 || at.WorkShare == nil {
		t.Fatalf("attribution = %+v", at)
	}
	if *at.WorkShare != 1000.0/4000.0 || *at.UnitShare != 700.0/4000.0 {
		t.Errorf("shares = %v, %v", *at.WorkShare, *at.UnitShare)
	}
	// Without SetWorks there is no join, and the branch table stays.
	r = read(nil)
	if len(r.ByWork) != 0 || len(r.ByUnit) != 0 || r.Attribution != nil || len(r.ByBranch) != 6 {
		t.Fatalf("no works: by work %d, by unit %d, attribution %v, by branch %d", len(r.ByWork), len(r.ByUnit), r.Attribution, len(r.ByBranch))
	}
	b, _ := r.JSON()
	for _, absent := range []string{"by_work", "by_unit", "attribution"} {
		if strings.Contains(string(b), absent) {
			t.Errorf("JSON holds %q without works", absent)
		}
	}
}
