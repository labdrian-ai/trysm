package telemetry

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const reviewData = "testdata/repo/edd/review-results"

// fixtureHistory loads testdata/repo-history.json, which dates the fixture
// files and names five fix commits: 1111 answers a result of alpha-work (round
// 1); 2222 names the result that reviewed 1111 by a 7-character head (round 2);
// 3333 names the result that reviewed 2222 (round 3, past the cap); 4444 names
// nothing parseable; 5555 names one result of each feature.
func fixtureHistory() History {
	b, err := os.ReadFile("testdata/repo-history.json")
	if err != nil {
		panic(err)
	}
	var h History
	if err := json.Unmarshal(b, &h); err != nil {
		panic(err)
	}
	return h
}

func counts(m map[string]int64) map[string]int64 {
	out := map[string]int64{}
	for k, v := range m {
		if v != 0 {
			out[k] = v
		}
	}
	return out
}

func TestReadReviewsCounts(t *testing.T) {
	r, stats, err := ReadReviews(reviewData, fixtureHistory())
	if err != nil {
		t.Fatal(err)
	}
	if want := (ReviewStats{Results: 5, VerifierReplies: 2, OtherFiles: 2, UnreadableFiles: 1}); stats != want {
		t.Fatalf("stats = %+v, want %+v", stats, want)
	}
	s := r.Summary
	if s.Results != 5 || s.ResultsWithFindings != 4 || s.Findings != 6 || s.VerifierReplies != 2 {
		t.Fatalf("summary = %+v", s.ReviewTotals)
	}
	for name, c := range map[string]struct{ got, want map[string]int64 }{
		"severity": {s.Severity, map[string]int64{"BLOCKER": 1, "CRITICAL": 1, "WARNING": 2, "SUGGESTION": 1, "other": 1}},
		"evidence": {s.Evidence, map[string]int64{"deterministic": 2, "inferential": 3, "other": 1}},
		"cause":    {s.Cause, map[string]int64{"introduced": 2, "unknown": 1, "worsened": 1, "behavior-activated": 1, "other": 1}},
		"verdicts": {s.Verdicts, map[string]int64{"reproduced": 1, "not-run": 1, "not-reproduced": 1, "other": 1}},
	} {
		if !reflect.DeepEqual(counts(c.got), c.want) {
			t.Errorf("%s = %v, want %v", name, counts(c.got), c.want)
		}
	}
	// Every known key is present, with 0, so the shape does not depend on the data.
	for _, key := range severities {
		if _, ok := r.ByMonth[0].Severity[key]; !ok {
			t.Errorf("severity %s missing from a group", key)
		}
	}
	if _, ok := s.Severity["other"]; !ok {
		t.Error("other must appear when a value outside the set was read")
	}
}

func TestReadReviewsGroups(t *testing.T) {
	r, _, err := ReadReviews(reviewData, fixtureHistory())
	if err != nil {
		t.Fatal(err)
	}
	key := func(groups []ReviewGroup) (keys []string, results []int64) {
		for _, g := range groups {
			keys, results = append(keys, g.Key), append(results, g.Results)
		}
		return
	}
	if keys, results := key(r.ByFeature); !reflect.DeepEqual(keys, []string{"alpha-work", "beta-work"}) || !reflect.DeepEqual(results, []int64{3, 2}) {
		t.Errorf("by feature = %v %v", keys, results)
	}
	// A file git does not know goes to "(undated)", which sorts first; the
	// verifier reply of beta-work is the only one in it.
	keys, results := key(r.ByMonth)
	if want := []string{"(undated)", "2026-11", "2026-12"}; !reflect.DeepEqual(keys, want) || !reflect.DeepEqual(results, []int64{0, 1, 4}) {
		t.Errorf("by month = %v %v", keys, results)
	}
	if got := r.ByMonth[0].VerifierReplies; got != 1 {
		t.Errorf("undated replies = %d", got)
	}
}

func TestFixRounds(t *testing.T) {
	r, _, err := ReadReviews(reviewData, fixtureHistory())
	if err != nil {
		t.Fatal(err)
	}
	f := r.Fixes
	if f.Commits != 5 || f.Since != "2026-12-05" || f.OverCap != 1 || !reflect.DeepEqual(f.ByRound, map[string]int64{"1": 3, "2": 1, "3": 1}) {
		t.Fatalf("fixes = %+v", f)
	}
	var got []string
	for _, g := range f.ByFeature {
		b, _ := json.Marshal(g.ByRound)
		got = append(got, fmt.Sprintf("%s %d %s", g.Key, g.Commits, b))
	}
	want := []string{`(unknown) 1 {"1":1}`, `alpha-work 3 {"1":2,"2":1}`, `beta-work 2 {"1":1,"3":1}`}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("by feature = %q, want %q", got, want)
	}
}

// With no fix commit the report says so with zeros, not with a missing section.
func TestNoFixCommits(t *testing.T) {
	r, _, err := ReadReviews(reviewData, History{})
	if err != nil {
		t.Fatal(err)
	}
	if f := r.Fixes; f.Commits != 0 || f.Since != "" || f.OverCap != 0 || len(f.ByRound) != 0 || f.ByFeature == nil || len(f.ByFeature) != 0 {
		t.Fatalf("fixes = %+v", f)
	}
	if got := r.ByMonth[0].Key; got != "(undated)" || len(r.ByMonth) != 1 {
		t.Fatalf("no dates must leave one undated group, got %+v", r.ByMonth)
	}
}

// A fix commit that names itself or a loop must not recurse forever.
func TestFixRoundsTerminateOnACycle(t *testing.T) {
	a, b := strings.Repeat("a", 40), strings.Repeat("b", 40)
	report := buildFixReport([]FixCommit{
		{Hash: a, Heads: []ResultRef{{b[:12], "1"}}},
		{Hash: b, Heads: []ResultRef{{a[:12], "1"}}},
		{Hash: strings.Repeat("c", 40), Heads: []ResultRef{{strings.Repeat("c", 12), "1"}}},
	}, nil)
	if report.Commits != 3 {
		t.Fatalf("%+v", report)
	}
}

// The report holds counts and category keys: nothing a finding, a verdict or a
// path says. The fixtures carry a sentinel in every field the reader must not
// decode.
func TestReviewReportHoldsNoText(t *testing.T) {
	r, _, err := ReadReviews(reviewData, fixtureHistory())
	if err != nil {
		t.Fatal(err)
	}
	b, err := r.JSON()
	if err != nil {
		t.Fatal(err)
	}
	for _, forbidden := range []string{"SECRET", "secret", "F1", ".json", ".go", reviewData, "/", "\\"} {
		if bytes.Contains(b, []byte(forbidden)) {
			t.Errorf("JSON holds %q:\n%s", forbidden, b)
		}
	}
}

func TestReviewsDeterministic(t *testing.T) {
	var out [2][]byte
	for i := range out {
		r, _, err := ReadReviews(reviewData, fixtureHistory())
		if err != nil {
			t.Fatal(err)
		}
		if out[i], err = r.JSON(); err != nil {
			t.Fatal(err)
		}
	}
	if !bytes.Equal(out[0], out[1]) {
		t.Fatal("output changed between two runs on the same input")
	}
}

func TestReviewsReadOnly(t *testing.T) {
	snap := func() map[string][32]byte {
		m := map[string][32]byte{}
		err := filepath.WalkDir(reviewData, func(path string, d os.DirEntry, err error) error {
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
	if _, _, err := ReadReviews(reviewData, fixtureHistory()); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(before, snap()) {
		t.Fatal("the reader modified a result file")
	}
}

func TestReadReviewsMissingRoot(t *testing.T) {
	if _, _, err := ReadReviews(filepath.Join(t.TempDir(), "missing"), History{}); err == nil {
		t.Fatal("a missing root must be an error")
	}
}

func TestFeatureOfResult(t *testing.T) {
	m := map[string]string{"aaaaaaaaaaaa-1": "alpha", "aaaaaaaaaaaa-10": "ten", "bbbbbbbbbbbb-2": "beta"}
	for _, tc := range []struct {
		ref  ResultRef
		want string
	}{
		{ResultRef{"aaaaaaaaaaaa", "1"}, "alpha"},
		{ResultRef{"aaaaaaaaaaaaffffffff", "1"}, "alpha"}, // a long head is cut to 12
		{ResultRef{"aaaaaaa", "10"}, "ten"},               // a short head matches by prefix
		{ResultRef{"aaaaaaa", "1"}, "alpha"},              // and the number must match whole
		{ResultRef{"bbbbbbb", "1"}, ""},
		{ResultRef{"cccccccccccc", "1"}, ""},
	} {
		if got := featureOfResult(m, tc.ref); got != tc.want {
			t.Errorf("%+v = %q, want %q", tc.ref, got, tc.want)
		}
	}
}
