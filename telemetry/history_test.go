package telemetry

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestParseFirstSeen(t *testing.T) {
	// git log is newest first; a file that was added under odd/ and again under
	// edd/ by the rename keeps the earliest date.
	out := "\x1e2026-12-02\n\nedd/review-results/alpha/aaaaaaaaaaaa-1.json\nedd/review-results/alpha/aaaaaaaaaaaa-1.sweep.json\n" +
		"\x1e2026-11-18\n\nedd/review-results/alpha/aaaaaaaaaaaa-1.json\nelsewhere/file.json\n" +
		"\x1e2026-10-05\n\nodd/review-results/alpha/aaaaaaaaaaaa-1.json\n" +
		"\x1e2026-10-01\n\n"
	got := ParseFirstSeen([]byte(out))
	want := map[string]string{"alpha/aaaaaaaaaaaa-1.json": "2026-10-05", "alpha/aaaaaaaaaaaa-1.sweep.json": "2026-12-02"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestParseFixLog(t *testing.T) {
	out := "\x1e" + strings.Repeat("a", 40) + "\x1f2026-12-05\x1ffix(x): one\n\nbody\n\nReview-Fix: e306ddc07a8c-2/F1, e306ddc07a8c-3/F1, e306ddc07a8c-3/F2\nRisk: none\n" +
		// two Review-Fix lines, a repeated result, a token that names none, a 7-character head
		"\x1e" + strings.Repeat("b", 40) + "\x1f2026-12-06\x1ffix(y): two\n\nReview-Fix: 1234567-4/F1, not-a-ref, E306DDC07A8C-1/F1\nReview-Fix: 1234567-4/F9\n" +
		// a line that only mentions the trailer, and a commit with none
		"\x1e" + strings.Repeat("c", 40) + "\x1f2026-12-07\x1fdocs: the Review-Fix: trailer is optional\n" +
		"\x1e" + strings.Repeat("d", 40) + "\x1f2026-12-08\x1fReview-Fix:\n"
	got := ParseFixLog([]byte(out))
	want := []FixCommit{
		{Hash: strings.Repeat("a", 40), Date: "2026-12-05", Heads: []ResultRef{{"e306ddc07a8c", "2"}, {"e306ddc07a8c", "3"}}},
		{Hash: strings.Repeat("b", 40), Date: "2026-12-06", Heads: []ResultRef{{"1234567", "4"}}},
		{Hash: strings.Repeat("d", 40), Date: "2026-12-08"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v\nwant %+v", got, want)
	}
}

// ReadHistory runs git for real on a throwaway repository: the dates come from
// the first commit that added a file under either results folder, and the
// rounds follow the hashes the trailers name.
func TestReadHistory(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
	repo := t.TempDir()
	run := func(date string, args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", repo, "-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false"}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_DATE="+date, "GIT_COMMITTER_DATE="+date)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	write := func(name, data string) {
		fixture(t, repo, name, data)
	}
	finding := `{"reply":{"findings":[{"severity":"WARNING","evidence_class":"deterministic","causal_disposition":"introduced"}]}}`
	run("2026-10-05T12:00:00Z", "init", "-q")
	write("odd/review-results/alpha-work/aaaaaaaaaaaa-1.json", finding)
	run("2026-10-05T12:00:00Z", "add", "-A")
	run("2026-10-05T12:00:00Z", "commit", "-q", "-m", "first review")
	// edd-rename: the file moves; --no-renames shows an add under the new name.
	run("2026-11-20T12:00:00Z", "mv", "odd", "edd")
	run("2026-11-20T12:00:00Z", "commit", "-q", "-m", "rename")
	write("work.txt", "fix")
	run("2026-12-05T12:00:00Z", "add", "-A")
	run("2026-12-05T12:00:00Z", "commit", "-q", "-m", "fix: one\n\nReview-Fix: aaaaaaaaaaaa-1/F1\nRisk: none")
	fix1 := run("2026-12-05T12:00:00Z", "rev-parse", "HEAD")
	write("edd/review-results/alpha-work/"+fix1[:12]+"-1.json", finding)
	write("work.txt", "fix again")
	run("2026-12-06T12:00:00Z", "add", "-A")
	run("2026-12-06T12:00:00Z", "commit", "-q", "-m", "fix: two\n\nReview-Fix: "+fix1[:12]+"-1/F1\nRisk: none")

	h, err := ReadHistory(repo)
	if err != nil {
		t.Fatal(err)
	}
	if got := h.FirstSeen["alpha-work/aaaaaaaaaaaa-1.json"]; got != "2026-10-05" {
		t.Errorf("first seen = %q, want the date of the add under the legacy folder", got)
	}
	if got := h.FirstSeen["alpha-work/"+fix1[:12]+"-1.json"]; got != "2026-12-06" {
		t.Errorf("first seen of the result added with the second fix = %q", got)
	}
	if len(h.Fixes) != 2 {
		t.Fatalf("fixes = %+v", h.Fixes)
	}
	r, _, err := ReadReviews(filepath.Join(repo, "edd", "review-results"), h)
	if err != nil {
		t.Fatal(err)
	}
	if f := r.Fixes; f.Commits != 2 || f.Since != "2026-12-05" || !reflect.DeepEqual(f.ByRound, map[string]int64{"1": 1, "2": 1}) || len(f.ByFeature) != 1 || f.ByFeature[0].Key != "alpha-work" {
		t.Fatalf("fixes = %+v", f)
	}
	if got := []string{r.ByMonth[0].Key, r.ByMonth[1].Key}; !reflect.DeepEqual(got, []string{"2026-10", "2026-12"}) {
		t.Errorf("months = %v", got)
	}
}

func TestReadHistoryNotARepository(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(t.TempDir()))
	_, err := ReadHistory(t.TempDir())
	if err == nil {
		t.Fatal("a folder that is not a repository must be an error")
	}
	if strings.Contains(err.Error(), os.TempDir()) {
		t.Fatalf("the error holds a path: %v", err)
	}
}
