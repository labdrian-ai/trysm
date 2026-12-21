package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"text/tabwriter"
	"time"

	"github.com/labdrian-ai/labdrian-sdd-overlay/telemetry"
)

// readCommits is the git reader; a test replaces it to run without a repository.
var readCommits = telemetry.ReadCommits

func runLaunches(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("launches", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	repo := fs.String("repo", ".", "")
	sinceText := fs.String("since", "", "")
	jsonOutput := fs.Bool("json", false, "")
	if fs.Parse(args) != nil || fs.NArg() != 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	var since time.Time
	if *sinceText != "" {
		var err error
		if since, err = time.Parse("2006-01-02", *sinceText); err != nil {
			fmt.Fprint(stderr, usage)
			return 2
		}
	}
	root := filepath.Join(*repo, "edd", "review-results")
	if _, err := os.Stat(root); err != nil {
		fmt.Fprintf(stderr, "launches: %v\n", err)
		return 1
	}
	commits, err := readCommits(*repo)
	if err != nil {
		fmt.Fprintf(stderr, "launches: %v\n", err)
		return 1
	}
	report, err := telemetry.ReadLaunches(root, commits, since)
	if err != nil {
		fmt.Fprintf(stderr, "launches: %v\n", err)
		return 1
	}
	fmt.Fprintf(stderr, "launches: commits=%d heads=%d not_in_history=%d before_since=%d\n", len(commits),
		report.Items.Heads+report.None.Heads+report.NoTrailer.Heads, report.Unknown, report.Before)
	if *jsonOutput {
		var b []byte
		if b, err = report.JSON(); err == nil {
			_, err = stdout.Write(b)
		}
	} else {
		err = humanLaunches(stdout, report)
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}

// severityText prints the counts as BLOCKER/CRITICAL/WARNING/SUGGESTION.
func severityText(c telemetry.SeverityCounts) string {
	return fmt.Sprintf("%d/%d/%d/%d", c["BLOCKER"], c["CRITICAL"], c["WARNING"], c["SUGGESTION"])
}

func humanLaunches(out io.Writer, r telemetry.LaunchReport) error {
	w := tabwriter.NewWriter(out, 0, 4, 2, ' ', tabwriter.AlignRight)
	since := r.Since
	if since == "" {
		since = "the start of the history"
	}
	fmt.Fprintf(w, "Reviewed commits made since %s; findings are BLOCKER/CRITICAL/WARNING/SUGGESTION\n", since)
	fmt.Fprintln(w, "Commits\tHeads\tLaunches\tWith a blind launch\tMain findings\tBlind findings\tOnly the blind\tHeads with only-blind\t")
	for _, line := range []struct {
		name string
		t    telemetry.LaunchTotals
	}{{"with a risk item", r.Items}, {"Risk: none", r.None}, {"no Risk trailer", r.NoTrailer}} {
		fmt.Fprintf(w, "%s\t%d\t%d\t%d\t%s\t%s\t%s\t%d (%d severe)\t\n", line.name, line.t.Heads, line.t.Launches, line.t.WithBlind,
			severityText(line.t.Main), severityText(line.t.BlindSev), severityText(line.t.OnlyBlind), line.t.HeadsOnlyBlind, line.t.HeadsOnlySev)
	}
	fmt.Fprintf(w, "\nHeads the history does not hold: %d; heads of commits before the day: %d\n", r.Unknown, r.Before)
	if len(r.Rows) > 0 {
		fmt.Fprintln(w, "\nCommits with a risk item")
		fmt.Fprintln(w, "Head\tFeature\tDate\tLaunches\tBlind\tMain\tBlind findings\tOnly the blind\t")
		for _, row := range r.Rows {
			fmt.Fprintf(w, "%s\t%s\t%s\t%d\t%d\t%s\t%s\t%s\t\n", row.Head, row.Feature, row.Date, row.Launches, row.Blind,
				severityText(row.Main), severityText(row.BlindSev), severityText(row.OnlyBlind))
		}
	}
	return w.Flush()
}
