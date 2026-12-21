package telemetry

import (
	"math/rand"
	"os"
	"os/exec"
	"reflect"
	"strings"
	"testing"
	"time"
)

func at(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return t
}

func specDiff(work string, lines ...string) string {
	return "diff --git a/" + W + "/" + work + "/spec.md b/" + W + "/" + work + "/spec.md\n" +
		"--- a/" + W + "/" + work + "/spec.md\n+++ b/" + W + "/" + work + "/spec.md\n@@ -1 +1 @@\n" + strings.Join(lines, "\n") + "\n"
}

func specRecord(hash, when, diffs string) string {
	return recordSep + hash + fieldSep + when + "\n\n" + diffs
}

func TestClosedUnits(t *testing.T) {
	for line, want := range map[string][]string{
		"+| U1 | Baseline. | A test passes. | Done: `baseline.md` (2026-12-21) |":          {"U1"},
		"+| U10 | Cut. | Check. | Built (2026-12-16, `0d81a34a`): the guard. |":            {"U10"},
		"+| U6b | Cut. | Check. | closed without building (trysm-efficiency-10) |":         {"U6b"},
		"+| U2 | Cut | Check. | Done |":                                                    {"U2"},
		"+- U1, 2026-12-15: done on `feat/x` (`f8449d58`).":                                {"U1"},
		"+- U1, 2026-12-14, built on `feat/x-u1`.":                                         {"U1"},
		"+- U2 done on 2026-12-13: `telemetry reviews`.":                                   {"U2"},
		"+- U15 built on 2026-12-11: main merged.":                                         {"U15"},
		"+- U10, U11 and U14 done on 2026-12-12: merged in that order.":                    {"U10", "U11", "U14"},
		"+- U3 script, 2026-12-14, built on `feat/x-u3`.":                                  nil,
		"+- U3 run 2, 2026-12-14, on v6.5.0: it printed ok.":                               nil,
		"+| U1 | Baseline. | A test passes. | Open |":                                      nil,
		"+| U1 | Baseline. | The check is done when it passes. | Open |":                   nil,
		"+| U1 | Baseline. | A test passes. |":                                             nil,
		"+| trysm-x-1 | 2026-12-21 | Done: the owner decided. | labdrian | \"ok\" |":       nil,
		"+- Close, 2026-12-16: the checks of U1 and U2 are met.":                           nil,
		"+- U4 is open, and what is done is not written yet because it needs a long wait.": nil,
		"+- U6 to U9, U12 and U13 left the work: done elsewhere.":                          nil,
		"-| U1 | Baseline. | A test passes. | Done |":                                      nil,
		" | U1 | Baseline. | A test passes. | Done |":                                      nil,
	} {
		if got := closedUnits(line); !reflect.DeepEqual(got, want) {
			t.Errorf("%q: units %v, want %v", line, got, want)
		}
	}
}

func TestParseSpecLog(t *testing.T) {
	log := specRecord("ccc333", "2026-12-12T10:00:00+00:00",
		specDiff("alpha", "+| U1 | Cut. | Check. | Done: edited again |")+
			specDiff("beta", "+- U1 done on 2026-12-12.")) +
		specRecord("aaa111", "2026-12-10T10:00:00+00:00",
			specDiff("alpha", "+| U1 | Cut. | Check. | Done: first |", "+| U2 | Cut. | Check. | Open |")+
				specDiff("beta", "+| U1 | Cut. | Check. | Open |")) +
		specRecord("bbb222", "2026-12-11T10:00:00+00:00",
			specDiff("alpha", "+| U2 | Cut. | Check. | Built (2026-12-11) |", "+| U10 | Cut. | Check. | Done |", "+| U3 | Cut. | Check. | Done |")) +
		recordSep + "bad header\n" + specDiff("alpha", "+| U9 | Cut. | Check. | Done |") +
		specRecord("ddd444", "2026-12-13T10:00:00+00:00",
			"diff --git a/"+P+"/README.md b/"+P+"/README.md\n+| U7 | Cut. | Check. | Done |\n")
	h := ParseSpecLog([]byte(log))
	want := []UnitClose{
		{"alpha", "U1", SpecCommit{"aaa111", at("2026-12-10T10:00:00Z")}},
		{"alpha", "U2", SpecCommit{"bbb222", at("2026-12-11T10:00:00Z")}},
		{"alpha", "U3", SpecCommit{"bbb222", at("2026-12-11T10:00:00Z")}},
		{"alpha", "U10", SpecCommit{"bbb222", at("2026-12-11T10:00:00Z")}},
		{"beta", "U1", SpecCommit{"ccc333", at("2026-12-12T10:00:00Z")}},
	}
	if !reflect.DeepEqual(h.Closed, want) {
		t.Fatalf("closed:\n got %+v\nwant %+v", h.Closed, want)
	}
	// The first commit of a spec is the earliest, not the first one in the log.
	if got := h.Started["alpha"]; got.Hash != "aaa111" {
		t.Errorf("alpha started at %+v", got)
	}
	if got := h.Started["beta"]; got.Hash != "aaa111" {
		t.Errorf("beta started at %+v", got)
	}
	if _, ok := h.Started["README"]; ok || len(h.Started) != 2 {
		t.Errorf("started = %+v", h.Started)
	}
}

func TestBuildWindows(t *testing.T) {
	h := SpecHistory{
		Started: map[string]SpecCommit{"alpha": {"s1", at("2026-12-01T00:00:00Z")}},
		Closed: []UnitClose{
			{"alpha", "U1", SpecCommit{"c1", at("2026-12-05T00:00:00Z")}},
			{"alpha", "U2", SpecCommit{"c2", at("2026-12-10T00:00:00Z")}},
			{"alpha", "U3", SpecCommit{"c2", at("2026-12-10T00:00:00Z")}},
			{"alpha", "U4", SpecCommit{"c3", at("2026-12-12T00:00:00Z")}},
			{"beta", "U1", SpecCommit{"c4", at("2026-12-11T00:00:00Z")}},
		},
	}
	got := BuildWindows(h, at("2026-12-09T00:00:00Z"))
	want := []Window{
		{"alpha", []string{"U2", "U3"}, "c2", at("2026-12-05T00:00:00Z"), at("2026-12-10T00:00:00Z")},
		{"beta", []string{"U1"}, "c4", time.Time{}, at("2026-12-11T00:00:00Z")},
		{"alpha", []string{"U4"}, "c3", at("2026-12-10T00:00:00Z"), at("2026-12-12T00:00:00Z")},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v\nwant %+v", got, want)
	}
	if all := BuildWindows(h, time.Time{}); len(all) != 5-1 || all[0].Hash != "c1" || all[0].Start != at("2026-12-01T00:00:00Z") {
		t.Fatalf("with no since: %+v", all)
	}
}

func windowsFixture() []Window {
	return []Window{
		{"alpha", []string{"U1"}, "a1", at("2026-12-09T08:00:00Z"), at("2026-12-09T12:00:00Z")},
		{"alpha", []string{"U2", "U3"}, "a2", at("2026-12-09T12:00:00Z"), at("2026-12-09T18:00:00Z")},
		{"beta", []string{"U1"}, "b1", at("2026-12-09T10:00:00Z"), at("2026-12-09T14:00:00Z")},
	}
}

func callAt(when, session, branch string, context, asks int64) Call {
	return Call{At: at(when), SessionID: session, Branch: branch, Role: "main", Input: context, Output: 1, Asks: asks}
}

func fixtureCalls() []Call {
	return []Call{
		callAt("2026-12-09T08:00:00Z", "s1", "main", 1, 0),                                                             // the start of a window is not in it: outside
		callAt("2026-12-09T09:00:00Z", "s1", "feat/alpha-u1", 10, 1),                                                   // alpha U1
		callAt("2026-12-09T10:30:00Z", "s1", "main", 100, 0),                                                           // alpha U1 and beta U1 hold it: ambiguous
		callAt("2026-12-09T10:30:00Z", "s1", "feat/beta-u1", 1000, 2),                                                  // the branch names beta: beta U1
		callAt("2026-12-09T10:30:00Z", "s1", "feat/gamma-u1", 7, 0),                                                    // a work with no window: outside
		callAt("2026-12-09T12:00:00Z", "s2", "feat/alpha-u1", 10000, 0),                                                // the end of a window is in it, the start of the next is not: alpha U1
		callAt("2026-12-09T13:00:00Z", "s2", "docs/alpha-close", 100000, 0),                                            // alpha U2 and U3
		{At: at("2026-12-09T15:00:00Z"), SessionID: "s2", Branch: "main", Role: "sub", AgentType: "Explore", Input: 5}, // alpha U2 and U3
		{At: at("2026-12-09T16:00:00Z"), SessionID: "s2", Branch: "main", Role: "sub", Input: 3},                       // alpha U2 and U3
		{SessionID: "s3", Input: 9},                                                                                    // no time: outside
		callAt("2026-12-09T19:00:00Z", "s3", "main", 11, 0),                                                            // after every window: outside
		callAt("2026-12-08T23:00:00Z", "s0", "main", 99999, 9),                                                         // before since
	}
}

func buildReport(calls []Call) UnitReport {
	u := NewUnitAggregator(windowsFixture(), []string{"alpha", "beta", "gamma"}, at("2026-12-09T00:00:00Z"))
	for _, c := range calls {
		u.Add(c)
	}
	return u.Report()
}

func TestUnitAssignment(t *testing.T) {
	r := buildReport(fixtureCalls())
	byKey := map[string]UnitRow{}
	for _, row := range r.Rows {
		byKey[row.Work+row.Commit] = row
	}
	if got := byKey["alphaa1"].Usage; got != (Usage{Calls: 2, Context: 10010, Output: 2, Asks: 1}) {
		t.Errorf("alpha U1 = %+v", got)
	}
	if got := byKey["betab1"].Usage; got != (Usage{Calls: 1, Context: 1000, Output: 1, Asks: 2}) {
		t.Errorf("beta U1 = %+v", got)
	}
	a2 := byKey["alphaa2"]
	if a2.Usage != (Usage{Calls: 3, Context: 100008, Output: 1}) || a2.Main.Calls != 1 || a2.Sub.Calls != 2 || a2.Sessions != 1 {
		t.Errorf("alpha U2 and U3 = %+v", a2)
	}
	wantAgents := []AgentUsage{{"main", Usage{Calls: 1, Context: 100000, Output: 1}}, {"Explore", Usage{Calls: 1, Context: 5}}, {"(sub)", Usage{Calls: 1, Context: 3}}}
	if !reflect.DeepEqual(a2.ByAgentType, wantAgents) {
		t.Errorf("agents = %+v", a2.ByAgentType)
	}
	if r.Ambiguous != (Usage{Calls: 1, Context: 100, Output: 1}) {
		t.Errorf("ambiguous = %+v", r.Ambiguous)
	}
	if r.Outside.Calls != 4 || r.Outside.Context != 1+7+9+11 {
		t.Errorf("outside = %+v", r.Outside)
	}
	if r.Before != 1 || r.Units != 4 || r.Since != "2026-12-09" {
		t.Errorf("before=%d units=%d since=%q", r.Before, r.Units, r.Since)
	}
}

// The context of the windows plus what no window owns is the total, and a call
// is in one place only.
func TestUnitsReconcileWithTheTotal(t *testing.T) {
	calls := fixtureCalls()
	r := buildReport(calls)
	sum := Usage{}
	for _, row := range r.Rows {
		sum.Calls += row.Calls
		sum.Context += row.Context
		sum.Output += row.Output
		sum.Asks += row.Asks
		if row.Main.Calls+row.Sub.Calls != row.Calls {
			t.Errorf("%s %v: main and sub do not add up: %+v", row.Work, row.Units, row)
		}
		var agents int64
		for _, a := range row.ByAgentType {
			agents += a.Calls
		}
		if agents != row.Calls {
			t.Errorf("%s %v: the agents hold %d of %d calls", row.Work, row.Units, agents, row.Calls)
		}
	}
	for _, rest := range []Usage{r.Outside, r.Ambiguous} {
		sum.Calls += rest.Calls
		sum.Context += rest.Context
		sum.Output += rest.Output
		sum.Asks += rest.Asks
	}
	if sum != r.Total {
		t.Fatalf("windows and the rest = %+v, total = %+v", sum, r.Total)
	}
	// 12 calls, one before since.
	if r.Total.Calls != int64(len(calls))-1 || r.Before != 1 {
		t.Fatalf("total = %+v before = %d", r.Total, r.Before)
	}
}

func TestUnitReportDoesNotDependOnTheOrderOfTheCalls(t *testing.T) {
	want := buildReport(fixtureCalls())
	again := buildReport(fixtureCalls())
	if !reflect.DeepEqual(want, again) {
		t.Fatal("the same calls gave two reports")
	}
	b1, _ := want.JSON()
	b2, _ := again.JSON()
	if string(b1) != string(b2) {
		t.Fatal("the same report printed twice differs")
	}
	rng := rand.New(rand.NewSource(7))
	for i := 0; i < 20; i++ {
		calls := fixtureCalls()
		rng.Shuffle(len(calls), func(a, b int) { calls[a], calls[b] = calls[b], calls[a] })
		if got := buildReport(calls); !reflect.DeepEqual(got, want) {
			t.Fatalf("shuffle %d changed the report:\n%+v\n%+v", i, got, want)
		}
	}
}

func TestPartialWindows(t *testing.T) {
	windows := []Window{
		{"alpha", []string{"U1"}, "a1", at("2026-12-09T08:00:00Z"), at("2026-12-09T12:00:00Z")},
		{"alpha", []string{"U2"}, "a2", at("2026-12-09T12:00:00Z"), at("2026-12-09T18:00:00Z")},
		{"beta", []string{"U1"}, "b1", time.Time{}, at("2026-12-09T18:00:00Z")},
	}
	u := NewUnitAggregator(windows, []string{"alpha", "beta"}, time.Time{})
	u.Add(callAt("2026-12-09T09:00:00Z", "s1", "main", 1, 0))
	u.Add(callAt("2026-12-09T13:00:00Z", "s1", "main", 1, 0))
	r := u.Report()
	// The log starts at 09:00, after the start of the first window; the second
	// opens inside the log; the third has no start.
	if got := []bool{r.Rows[0].Partial, r.Rows[1].Partial, r.Rows[2].Partial}; !reflect.DeepEqual(got, []bool{true, false, true}) {
		t.Fatalf("partial = %v", got)
	}
	if r.LogStart != "2026-12-09T09:00:00Z" {
		t.Fatalf("log start = %q", r.LogStart)
	}
}

func TestSessionStats(t *testing.T) {
	windows := []Window{
		{"alpha", []string{"U1"}, "a1", at("2026-12-09T08:00:00Z"), at("2026-12-09T10:30:00Z")},       // inside s1 and s2: the one that started last
		{"alpha", []string{"U2", "U3"}, "a2", at("2026-12-09T10:30:00Z"), at("2026-12-09T11:30:00Z")}, // inside s1 only
		{"alpha", []string{"U4"}, "a3", at("2026-12-09T11:30:00Z"), at("2026-12-09T20:00:00Z")},       // inside none
	}
	u := NewUnitAggregator(windows, []string{"alpha"}, time.Time{})
	for _, c := range []Call{
		callAt("2026-12-09T09:00:00Z", "s1", "main", 1, 0), callAt("2026-12-09T12:00:00Z", "s1", "main", 1, 0),
		callAt("2026-12-09T10:00:00Z", "s2", "main", 1, 0), callAt("2026-12-09T11:00:00Z", "s2", "main", 1, 0),
		callAt("2026-12-09T13:00:00Z", "s3", "main", 1, 0),
		callAt("2026-12-09T14:00:00Z", "s4", "main", 1, 0),
	} {
		u.Add(c)
	}
	s := u.Report().Sessions
	// s1 closed U2 and U3 (a2); s2 closed U1 (a1); s3 and s4 closed none; U4 is outside.
	want := SessionStats{Sessions: 4, UnitsInside: 3, UnitsOutside: 1, ByUnitsClosed: [4]int{2, 1, 1, 0}}
	if s != want {
		t.Fatalf("sessions = %+v, want %+v", s, want)
	}
}

func TestReadSpecHistory(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
	repo := t.TempDir()
	run := func(date string, args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", repo, "-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false"}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_DATE="+date, "GIT_COMMITTER_DATE="+date)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	commit := func(date, spec, msg string) {
		fixture(t, repo, W+"/alpha/spec.md", spec)
		run(date, "add", "-A")
		run(date, "commit", "-q", "-m", msg)
	}
	table := "| Unit | What | Check | State |\n|---|---|---|---|\n"
	run("2026-12-09T09:00:00Z", "init", "-q")
	commit("2026-12-09T09:00:00Z", table+"| U1 | One. | Check. | Open |\n| U2 | Two. | Check. | Open |\n", "define")
	commit("2026-12-09T12:00:00Z", table+"| U1 | One. | Check. | Done: `abc` |\n| U2 | Two. | Check. | Open |\n", "unit one")
	commit("2026-12-10T12:00:00Z", table+"| U1 | One. | Check. | Done: `abc`, edited |\n| U2 | Two. | Check. | Built (2026-12-10) |\n", "unit two")
	h, err := ReadSpecHistory(repo)
	if err != nil {
		t.Fatal(err)
	}
	if len(h.Closed) != 2 || h.Closed[0].Unit != "U1" || !h.Closed[0].At.Equal(at("2026-12-09T12:00:00Z")) || h.Closed[1].Unit != "U2" || !h.Closed[1].At.Equal(at("2026-12-10T12:00:00Z")) {
		t.Fatalf("closed = %+v", h.Closed)
	}
	if got := h.Started["alpha"]; !got.At.Equal(at("2026-12-09T09:00:00Z")) {
		t.Fatalf("started = %+v", got)
	}
	w := BuildWindows(h, time.Time{})
	if len(w) != 2 || !w[0].Start.Equal(at("2026-12-09T09:00:00Z")) || !w[1].Start.Equal(at("2026-12-09T12:00:00Z")) {
		t.Fatalf("windows = %+v", w)
	}
}

func TestUnitLess(t *testing.T) {
	got := []string{"U10", "U2", "U6b", "U6", "U1"}
	for i := 0; i < len(got); i++ {
		for j := i + 1; j < len(got); j++ {
			if unitLess(got[j], got[i]) {
				got[i], got[j] = got[j], got[i]
			}
		}
	}
	if want := []string{"U1", "U2", "U6", "U6b", "U10"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v", got)
	}
}
