package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/telemetry"
)

const repo = "../../testdata/repo"
const reviewStats = "reviews: results=5 verifier_replies=2 other_files=2 unreadable_files=1\n"

// fixtureHistory replaces the git reader with the history of testdata/repo-history.json.
func fixtureHistory(t *testing.T) {
	t.Helper()
	b, err := os.ReadFile("../../testdata/repo-history.json")
	if err != nil {
		t.Fatal(err)
	}
	var h telemetry.History
	if err := json.Unmarshal(b, &h); err != nil {
		t.Fatal(err)
	}
	old := readHistory
	readHistory = func(string) (telemetry.History, error) { return h, nil }
	t.Cleanup(func() { readHistory = old })
}

func reviews(t *testing.T, extra ...string) string {
	t.Helper()
	fixtureHistory(t)
	code, out, err := invoke(t, append([]string{"reviews", "--repo", repo}, extra...)...)
	if code != 0 || err != reviewStats {
		t.Fatalf("code=%d stderr=%q, want 0 / %q", code, err, reviewStats)
	}
	return out
}

func TestReviewsHumanGolden(t *testing.T) {
	got := reviews(t)
	path := data + "/golden/reviews.txt"
	if *update {
		if err := os.WriteFile(path, []byte(got), 0644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Fatalf("human output differs from %s:\n%s", path, got)
	}
}

func TestReviewsJSONMatchesLibrary(t *testing.T) {
	fixtureHistory(t)
	h, _ := readHistory("")
	r, _, err := telemetry.ReadReviews(repo+"/edd/review-results", h)
	if err != nil {
		t.Fatal(err)
	}
	want, err := r.JSON()
	if err != nil {
		t.Fatal(err)
	}
	if got := reviews(t, "--json"); got != string(want) {
		t.Fatalf("JSON differs from ReviewReport.JSON():\n%s", got)
	}
}

// Neither output holds text of a finding or a verdict, a location, a command or a
// path: the fixtures carry a sentinel in each.
func TestReviewsPrivacy(t *testing.T) {
	for _, args := range [][]string{nil, {"--json"}} {
		out := reviews(t, args...)
		for _, forbidden := range []string{"SECRET", "secret", ".json", ".go", "edd/", "testdata", "files=", "F1"} {
			if strings.Contains(out, forbidden) {
				t.Fatalf("stdout holds %q:\n%s", forbidden, out)
			}
		}
	}
}

func TestReviewsDeterministic(t *testing.T) {
	for _, args := range [][]string{nil, {"--json"}} {
		if a, b := reviews(t, args...), reviews(t, args...); a != b {
			t.Fatal("output changed")
		}
	}
}

func TestReviewsTop(t *testing.T) {
	out := reviews(t, "--top", "1")
	if got, want := rowKeys(t, out, "By feature"), []string{"alpha-work", "…"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("By feature = %q, want %q", got, want)
	}
	if !strings.Contains(out, "… and 1 more") {
		t.Fatalf("no truncation note:\n%s", out)
	}
	// The latest month stays, as for the days of the cost report, with no note.
	if got, want := rowKeys(t, out, "By month"), []string{"2026-12"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("By month = %q, want %q", got, want)
	}
	if got := rowKeys(t, out, "Fix commits (Review-Fix trailer, since 2026-12-05; earlier rounds carry no trailer)"); !reflect.DeepEqual(got, []string{"all", "alpha-work", "…"}) {
		t.Fatalf("fix rows = %q", got)
	}
}

func TestReviewsNoFixCommits(t *testing.T) {
	old := readHistory
	t.Cleanup(func() { readHistory = old })
	readHistory = func(string) (telemetry.History, error) { return telemetry.History{}, nil }
	code, out, _ := invoke(t, "reviews", "--repo", repo)
	if code != 0 || !strings.Contains(out, "Fix commits (Review-Fix trailer): none\n") {
		t.Fatalf("code=%d\n%s", code, out)
	}
}

func TestReviewsUsageErrors(t *testing.T) {
	for _, args := range [][]string{{"reviews", "--bad"}, {"reviews", "--top", "0"}, {"reviews", "--top", "x"}, {"reviews", "extra"}, {"reviews", "--repo"}} {
		code, out, err := invoke(t, args...)
		if code != 2 || out != "" || !strings.Contains(err, "telemetry reviews [--repo DIR]") {
			t.Fatalf("args=%v code=%d out=%q err=%q", args, code, out, err)
		}
	}
}

func TestReviewsFailures(t *testing.T) {
	old := readHistory
	t.Cleanup(func() { readHistory = old })
	// No results folder: exit 1 before git runs.
	readHistory = func(string) (telemetry.History, error) { t.Fatal("git ran"); return telemetry.History{}, nil }
	empty := t.TempDir()
	if code, out, err := invoke(t, "reviews", "--repo", empty); code != 1 || out != "" || !strings.HasPrefix(err, "reviews: ") {
		t.Fatalf("code=%d out=%q err=%q", code, out, err)
	}
	// Git fails: exit 1, nothing on stdout, and no stats line.
	readHistory = func(string) (telemetry.History, error) { return telemetry.History{}, errors.New("git log failed") }
	if code, out, err := invoke(t, "reviews", "--repo", repo); code != 1 || out != "" || err != "reviews: git log failed\n" {
		t.Fatalf("code=%d out=%q err=%q", code, out, err)
	}
}

func TestReviewsReadOnly(t *testing.T) {
	snap := func() map[string][32]byte {
		m := map[string][32]byte{}
		root, err := filepath.Abs(repo)
		if err != nil {
			t.Fatal(err)
		}
		err = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			b, err := os.ReadFile(path)
			m[path] = sha256.Sum256(b)
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	before := snap()
	reviews(t)
	reviews(t, "--json")
	if !reflect.DeepEqual(before, snap()) {
		t.Fatal("fixture files changed")
	}
}
