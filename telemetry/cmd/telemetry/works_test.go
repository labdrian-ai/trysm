package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/telemetry"
)

const works = data + "/works"

// The fixtures read 1k on a unit branch of demo-work, 2k on a branch that names
// demo-work and no unit, and 4k on branches that name none: 7k in all.
func TestWorksHumanGolden(t *testing.T) {
	code, got, err := invoke(t, "report", "--claude-root", data+"/claude", "--works", works)
	if code != 0 || err != stats {
		t.Fatalf("code=%d stderr=%q", code, err)
	}
	path := data + "/golden/report-works.txt"
	if *update {
		if err := os.WriteFile(path, []byte(got), 0644); err != nil {
			t.Fatal(err)
		}
	}
	want, err2 := os.ReadFile(path)
	if err2 != nil {
		t.Fatal(err2)
	}
	if got != string(want) {
		t.Fatalf("human output differs from %s:\n%s", path, got)
	}
	if !strings.Contains(got, "Context on a branch that names a work: 42.9%; a unit: 14.3% (units with a figure: 1; work folders: 2)") {
		t.Fatalf("no attribution line:\n%s", got)
	}
}

func TestWorksJSON(t *testing.T) {
	code, out, err := invoke(t, "report", "--claude-root", data+"/claude", "--works", works, "--json")
	var r telemetry.Report
	if jerr := json.Unmarshal([]byte(out), &r); jerr != nil {
		t.Fatal(jerr)
	}
	if code != 0 || err != stats || r.Attribution == nil {
		t.Fatalf("code=%d stderr=%q attribution=%v", code, err, r.Attribution)
	}
	keys := func(groups []telemetry.Group) []string {
		var k []string
		for _, g := range groups {
			k = append(k, g.Key)
		}
		return k
	}
	if got, want := keys(r.ByWork), []string{"(none)", "demo-work"}; !reflect.DeepEqual(got, want) {
		t.Errorf("by work = %v", got)
	}
	if got, want := keys(r.ByUnit), []string{"(none)", "demo-work-u1"}; !reflect.DeepEqual(got, want) {
		t.Errorf("by unit = %v", got)
	}
	if a := r.Attribution; a.Works != 2 || a.Units != 1 || a.WorkShare == nil || *a.WorkShare != 3000.0/7000 || *a.UnitShare != 1000.0/7000 {
		t.Errorf("attribution = %+v", a)
	}
	// Without --works the report has no join, whatever the logs hold.
	if _, plain, _ := invoke(t, "report", "--claude-root", data+"/claude", "--json"); strings.Contains(plain, "by_work") || strings.Contains(plain, "attribution") {
		t.Error("the join appears without --works")
	}
}

func TestWorksDeterministic(t *testing.T) {
	for _, extra := range [][]string{{"--works", works}, {"--works", works, "--json"}, {"--project", "a", "--works", works}} {
		args := append([]string{"report", "--claude-root", data + "/claude"}, extra...)
		_, a, _ := invoke(t, args...)
		_, b, _ := invoke(t, args...)
		if a != b || a == "" {
			t.Fatalf("output changed or empty for %v", extra)
		}
	}
}

func TestWorksMissing(t *testing.T) {
	code, out, err := invoke(t, "report", "--claude-root", data+"/claude", "--works", filepath.Join(t.TempDir(), "missing"))
	if code != 1 || out != "" || !strings.HasPrefix(err, "works: ") {
		t.Fatalf("code=%d out=%q err=%q", code, out, err)
	}
}

func TestProjectFilter(t *testing.T) {
	code, out, err := invoke(t, "report", "--claude-root", data+"/claude", "--project", "alph")
	if code != 0 || err != stats+"project: calls=2 of 4\n" {
		t.Fatalf("code=%d stderr=%q", code, err)
	}
	if got, want := rowKeys(t, out, "By project"), []string{"alpha"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("by project = %v", got)
	}
	code, out, err = invoke(t, "report", "--claude-root", data+"/claude", "--project", "nothing")
	if code != 1 || out != "" || err != stats+"project: calls=0 of 4\nno call matches the project\n" {
		t.Fatalf("code=%d out=%q stderr=%q", code, out, err)
	}
}
