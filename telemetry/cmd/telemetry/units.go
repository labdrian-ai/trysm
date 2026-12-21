package main

import (
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/labdrian-ai/labdrian-sdd-overlay/telemetry"
)

// readSpecHistory is the git reader; a test replaces it to run without a repository.
var readSpecHistory = telemetry.ReadSpecHistory

func runUnits(args []string, stdout, stderr io.Writer, home string) int {
	fs := flag.NewFlagSet("units", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var roots []string
	fs.Func("claude-root", "", func(v string) error { roots = append(roots, v); return nil })
	repo := fs.String("repo", ".", "")
	var projects []string
	fs.Func("project", "", func(v string) error { projects = append(projects, v); return nil })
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
	works, err := telemetry.ReadWorks(filepath.Join(*repo, "docs", "playbook", "works"))
	if err != nil {
		fmt.Fprintf(stderr, "units: %v\n", err)
		return 1
	}
	history, err := readSpecHistory(*repo)
	if err != nil {
		fmt.Fprintf(stderr, "units: %v\n", err)
		return 1
	}
	windows := telemetry.BuildWindows(history, since)
	a := telemetry.NewUnitAggregator(windows, works, since)
	kept, read, err := readCalls(roots, projects, home, stderr, a.Add)
	if err != nil {
		return 1
	}
	fmt.Fprintf(stderr, "units: calls=%d of %d windows=%d closed=%d works=%d\n", kept, read, len(windows), len(history.Closed), len(works))
	if kept == 0 {
		fmt.Fprintln(stderr, "no call matches the project")
		return 1
	}
	report := a.Report()
	if *jsonOutput {
		var b []byte
		if b, err = report.JSON(); err == nil {
			_, err = stdout.Write(b)
		}
	} else {
		err = humanUnits(stdout, report)
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}

// readCalls reads every root, with the default one when none is named, and
// gives add the calls of the projects that match. It prints one stats line for
// each root, and the error, to stderr.
func readCalls(roots, projects []string, home string, stderr io.Writer, add func(telemetry.Call)) (kept, read int64, err error) {
	if len(roots) == 0 {
		roots = []string{filepath.Join(home, ".claude/projects")}
	}
	for _, root := range roots {
		stats, err := telemetry.ReadClaude(root, func(c telemetry.Call) {
			if matchesProject(c.Project, projects) {
				kept++
				add(c)
			}
		})
		if err != nil {
			fmt.Fprintf(stderr, "claude: %v\n", err)
			return kept, read, err
		}
		read += stats.Calls
		fmt.Fprintf(stderr, "claude: files=%d lines=%d calls=%d skipped=%d no_id=%d duplicates=%d unreadable_files=%d\n", stats.Files, stats.Lines, stats.Calls, stats.Skipped, stats.NoID, stats.Duplicates, stats.UnreadableFiles)
	}
	return kept, read, nil
}

// matchesProject says whether the folder of a project holds one of the texts;
// with no text every project does. A repository can be several folders: its
// checkout, its worktrees and a clone of it.
func matchesProject(folder string, texts []string) bool {
	for _, text := range texts {
		if strings.Contains(folder, text) {
			return true
		}
	}
	return len(texts) == 0
}

func perUnit(n int64, units int) string {
	if units == 0 {
		return "-"
	}
	return compact(n / int64(units))
}

func percent(part, whole int64) string {
	if whole == 0 {
		return "-"
	}
	return fmt.Sprintf("%.0f%%", float64(part)*100/float64(whole))
}

// humanUnits prints the three measures of each window of closed units: the
// context read for each unit, the questions asked for each unit, and, below,
// the units closed per session.
func humanUnits(out io.Writer, r telemetry.UnitReport) error {
	w := tabwriter.NewWriter(out, 0, 4, 2, ' ', tabwriter.AlignRight)
	since := r.Since
	if since == "" {
		since = "the start of the logs"
	}
	fmt.Fprintf(w, "Units closed since %s; the logs hold calls from %s to %s\n", since, r.LogStart, r.LogEnd)
	fmt.Fprintln(w, "Work\tUnits\tClosed\tCalls\tContext\tCtx/unit\tQuestions\tSub ctx\tSessions\tPartial\t")
	var inWindows telemetry.Usage
	for _, row := range r.Rows {
		partial := ""
		if row.Partial {
			partial = "yes"
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\t%d\t%s\t%d\t%s\t\n", row.Work, strings.Join(row.Units, ","), row.Closed[:10],
			compact(row.Calls), compact(row.Context), perUnit(row.Context, len(row.Units)), row.Asks,
			percent(row.Sub.Context, row.Context), row.Sessions, partial)
		inWindows.Calls += row.Calls
		inWindows.Context += row.Context
		inWindows.Asks += row.Asks
	}
	if err := w.Flush(); err != nil {
		return err
	}
	fmt.Fprintln(out)
	w = tabwriter.NewWriter(out, 0, 4, 2, ' ', tabwriter.AlignRight)
	fmt.Fprintln(w, "Calls\tCount\tContext\t")
	for _, line := range []struct {
		name string
		u    telemetry.Usage
	}{{"in a window", inWindows}, {"outside every window", r.Outside}, {"ambiguous", r.Ambiguous}, {"total", r.Total}} {
		fmt.Fprintf(w, "%s\t%s\t%s\t\n", line.name, compact(line.u.Calls), compact(line.u.Context))
	}
	if err := w.Flush(); err != nil {
		return err
	}
	s := r.Sessions
	fmt.Fprintf(out, "\nBefore --since: %s calls, left out\n", compact(r.Before))
	fmt.Fprintf(out, "Units closed: %d (%d inside a session, %d outside)\n", r.Units, s.UnitsInside, s.UnitsOutside)
	fmt.Fprintf(out, "Sessions: %d (closing 0, 1, 2, 3 or more units: %d, %d, %d, %d)\n", s.Sessions, s.ByUnitsClosed[0], s.ByUnitsClosed[1], s.ByUnitsClosed[2], s.ByUnitsClosed[3])
	if s.Sessions > 0 {
		fmt.Fprintf(out, "Units closed per session: %.2f\n", float64(s.UnitsInside)/float64(s.Sessions))
	}
	if r.Units > 0 {
		fmt.Fprintf(out, "Context read per unit: %s\nQuestions per unit: %.2f\n", compact(inWindows.Context/int64(r.Units)), float64(inWindows.Asks)/float64(r.Units))
	}
	return nil

}
