package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"text/tabwriter"

	"github.com/labdrian-ai/labdrian-sdd-overlay/telemetry"
)

// readHistory is the git reader; a test replaces it to run without a repository.
var readHistory = telemetry.ReadHistory

func runReviews(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("reviews", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	repo := fs.String("repo", ".", "")
	jsonOutput := fs.Bool("json", false, "")
	top := fs.Int("top", 10, "")
	if fs.Parse(args) != nil || fs.NArg() != 0 || *top <= 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	root := filepath.Join(*repo, "edd", "review-results")
	if _, err := os.Stat(root); err != nil {
		fmt.Fprintf(stderr, "reviews: %v\n", err)
		return 1
	}
	history, err := readHistory(*repo)
	if err != nil {
		fmt.Fprintf(stderr, "reviews: %v\n", err)
		return 1
	}
	report, stats, err := telemetry.ReadReviews(root, history)
	if err != nil {
		fmt.Fprintf(stderr, "reviews: %v\n", err)
		return 1
	}
	fmt.Fprintf(stderr, "reviews: results=%d verifier_replies=%d other_files=%d unreadable_files=%d\n", stats.Results, stats.VerifierReplies, stats.OtherFiles, stats.UnreadableFiles)
	if *jsonOutput {
		var b []byte
		if b, err = report.JSON(); err == nil {
			_, err = stdout.Write(b)
		}
	} else {
		err = humanReviews(stdout, report, *top)
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}

// humanReviews prints the review counts as tables. --top keeps the N features
// with most results (then a note counting the rest) and the latest N months.
func humanReviews(out io.Writer, r telemetry.ReviewReport, top int) error {
	w := tabwriter.NewWriter(out, 0, 4, 2, ' ', tabwriter.AlignRight)
	sections := []struct {
		name   string
		groups []telemetry.ReviewGroup
		keep   keepMode
	}{
		{"Summary", []telemetry.ReviewGroup{r.Summary}, keepAll},
		{"By feature", r.ByFeature, keepTop},
		{"By month", r.ByMonth, keepLatest},
	}
	for i, section := range sections {
		if i > 0 {
			fmt.Fprintln(w)
		}
		fmt.Fprintln(w, section.name)
		fmt.Fprintln(w, "Key\tResults\tWith findings\tFindings\tBLOCKER\tCRITICAL\tWARNING\tSUGGESTION\tReproduced\tNot reproduced\tNot run\t")
		rows := append([]telemetry.ReviewGroup(nil), section.groups...)
		cut := 0
		switch section.keep {
		case keepTop:
			sort.Slice(rows, func(i, j int) bool {
				if rows[i].Results == rows[j].Results {
					return rows[i].Key < rows[j].Key
				}
				return rows[i].Results > rows[j].Results
			})
			if len(rows) > top {
				cut = len(rows) - top
				rows = rows[:top]
			}
		case keepLatest:
			if len(rows) > top {
				rows = rows[len(rows)-top:]
			}
		}
		for _, g := range rows {
			fmt.Fprintf(w, "%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t\n", g.Key, g.Results, g.ResultsWithFindings, g.Findings,
				g.Severity["BLOCKER"], g.Severity["CRITICAL"], g.Severity["WARNING"], g.Severity["SUGGESTION"],
				g.Verdicts["reproduced"], g.Verdicts["not-reproduced"], g.Verdicts["not-run"])
		}
		if cut > 0 {
			fmt.Fprintf(w, "… and %d more\n", cut)
		}
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Evidence and cause of the findings")
	fmt.Fprintln(w, "Key\tFindings\t")
	for _, set := range []struct {
		name   string
		counts map[string]int64
	}{{"evidence", r.Summary.Evidence}, {"cause", r.Summary.Cause}} {
		for _, key := range sortedKeys(set.counts) {
			fmt.Fprintf(w, "%s %s\t%d\t\n", set.name, key, set.counts[key])
		}
	}
	f := r.Fixes
	fmt.Fprintln(w)
	if f.Since == "" {
		fmt.Fprintln(w, "Fix commits (Review-Fix trailer): none")
	} else {
		fmt.Fprintf(w, "Fix commits (Review-Fix trailer, since %s; earlier rounds carry no trailer)\n", f.Since)
	}
	fmt.Fprintln(w, "Key\tCommits\tRound 1\tRound 2\tOver the cap\t")
	fmt.Fprintf(w, "all\t%d\t%d\t%d\t%d\t\n", f.Commits, f.ByRound["1"], f.ByRound["2"], f.OverCap)
	rows := append([]telemetry.FixGroup(nil), f.ByFeature...)
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Commits == rows[j].Commits {
			return rows[i].Key < rows[j].Key
		}
		return rows[i].Commits > rows[j].Commits
	})
	cut := 0
	if len(rows) > top {
		cut, rows = len(rows)-top, rows[:top]
	}
	for _, g := range rows {
		over := int64(0)
		for round, n := range g.ByRound {
			if round != "1" && round != "2" {
				over += n
			}
		}
		fmt.Fprintf(w, "%s\t%d\t%d\t%d\t%d\t\n", g.Key, g.Commits, g.ByRound["1"], g.ByRound["2"], over)
	}
	if cut > 0 {
		fmt.Fprintf(w, "… and %d more\n", cut)
	}
	return w.Flush()
}

func sortedKeys(m map[string]int64) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
