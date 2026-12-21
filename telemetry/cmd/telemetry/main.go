package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/labdrian-ai/labdrian-sdd-overlay/telemetry"
)

const usage = `Usage: telemetry report [--claude-root DIR] [--json] [--top N] [--prices FILE] [--project TEXT] [--works DIR]
  --claude-root DIR  Claude logs (default $HOME/.claude/projects)
  --json             Print exactly Report.JSON(); stats stay on stderr
  --top N            Model/agent/project rows and latest days (default 10; positive)
  --prices FILE      User-supplied USD/million-token prices; estimates are separate
  --project TEXT     Only the projects whose folder name holds TEXT
  --works DIR        Work folders (docs/playbook/works): adds the by work and by unit join of the branch
A missing default root is skipped; an explicit missing root is an error.

       telemetry reviews [--repo DIR] [--json] [--top N]
  --repo DIR         Repository whose edd/review-results and git history are read (default .)
  --json             Print exactly ReviewReport.JSON(); stats stay on stderr
  --top N            Feature rows and latest months (default 10; positive)

       telemetry loop [--repo DIR] [--skip-work NAME]... [--ids] [--json]
  --repo DIR         Repository whose docs/playbook/works decisions and git history are read (default .)
  --skip-work NAME   Leave a work out, as a holder of rule rows and as a source of later rows (repeatable)
  --ids              Add the IDs of the later rows to each line
  --json             Print exactly LoopReport.JSON(); stats stay on stderr

       telemetry units [--claude-root DIR]... [--repo DIR] [--project TEXT]... [--since YYYY-MM-DD] [--json]
  --claude-root DIR  Claude logs (default $HOME/.claude/projects); repeat it for each instance that ran the repository
  --repo DIR         Repository whose work specs and git history say when each unit was closed (default .)
  --project TEXT     Only the projects whose folder name holds TEXT; repeat it for each checkout or clone of the repository
  --since YYYY-MM-DD Report the units closed on or after that day, and leave out the calls before it
  --json             Print exactly UnitReport.JSON(); stats stay on stderr

       telemetry launches [--repo DIR] [--since YYYY-MM-DD] [--json]
  --repo DIR         Repository whose edd/review-results and git history are read (default .)
  --since YYYY-MM-DD Report the reviewed commits made on or after that day
  --json             Print exactly LaunchReport.JSON(); stats stay on stderr

       telemetry skills [--claude-root DIR]... [--project TEXT]... [--skill NAME]... [--since YYYY-MM-DD] [--json]
  --skill NAME       A skill by its name without its plugin (repeatable; default audit and close)
  --since YYYY-MM-DD Keep the calls on or after that day
  --json             Print exactly SkillRunReport.JSON(); stats stay on stderr
`

func main() {
	home, _ := os.UserHomeDir()
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, home))
}

func run(args []string, stdout, stderr io.Writer, home string) int {
	badUsage := func() int { fmt.Fprint(stderr, usage); return 2 }
	if len(args) > 0 && args[0] == "reviews" {
		return runReviews(args[1:], stdout, stderr)
	}
	if len(args) > 0 && args[0] == "loop" {
		return runLoop(args[1:], stdout, stderr)
	}
	if len(args) > 0 && args[0] == "units" {
		return runUnits(args[1:], stdout, stderr, home)
	}
	if len(args) > 0 && args[0] == "launches" {
		return runLaunches(args[1:], stdout, stderr)
	}
	if len(args) > 0 && args[0] == "skills" {
		return runSkills(args[1:], stdout, stderr, home)
	}
	if len(args) == 0 || args[0] != "report" {
		return badUsage()
	}
	fs := flag.NewFlagSet("report", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	claude := fs.String("claude-root", filepath.Join(home, ".claude/projects"), "")
	jsonOutput := fs.Bool("json", false, "")
	top := fs.Int("top", 10, "")
	pricesPath := fs.String("prices", "", "")
	project := fs.String("project", "", "")
	worksDir := fs.String("works", "", "")
	if fs.Parse(args[1:]) != nil || fs.NArg() != 0 || *top <= 0 {
		return badUsage()
	}
	explicit := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { explicit[f.Name] = true })
	var prices telemetry.PriceTable
	if explicit["prices"] {
		var err error
		prices, err = telemetry.LoadPrices(*pricesPath)
		if err != nil {
			fmt.Fprintf(stderr, "prices: %v\n", err)
			return 1
		}
	}
	a := telemetry.NewAggregator(prices)
	if explicit["works"] {
		works, err := telemetry.ReadWorks(*worksDir)
		if err != nil {
			fmt.Fprintf(stderr, "works: %v\n", err)
			return 1
		}
		a.SetWorks(works)
	}
	add, kept := a.Add, int64(0)
	if explicit["project"] {
		add = func(c telemetry.Call) {
			if strings.Contains(c.Project, *project) {
				kept++
				a.Add(c)
			}
		}
	}
	stats, err := telemetry.ReadClaude(*claude, add)
	switch {
	case err != nil && os.IsNotExist(err) && !explicit["claude-root"]:
		fmt.Fprintf(stderr, "claude: not found: %s (skipped default root)\n", *claude)
	case err != nil:
		fmt.Fprintf(stderr, "claude: %v\n", err)
		return 1
	default:
		fmt.Fprintf(stderr, "claude: files=%d lines=%d calls=%d skipped=%d no_id=%d duplicates=%d unreadable_files=%d\n", stats.Files, stats.Lines, stats.Calls, stats.Skipped, stats.NoID, stats.Duplicates, stats.UnreadableFiles)
	}
	if stats.Read == 0 {
		fmt.Fprintln(stderr, "no readable source")
		return 1
	}
	if explicit["project"] {
		fmt.Fprintf(stderr, "project: calls=%d of %d\n", kept, stats.Calls)
		if kept == 0 {
			fmt.Fprintln(stderr, "no call matches the project")
			return 1
		}
	}
	r := a.Report()
	if explicit["prices"] {
		fmt.Fprintf(stderr, "prices: models=%d estimated_calls=%d unpriced_calls=%d\n", prices.Len(), r.Summary.EstimatedCalls, r.Summary.Calls-r.Summary.CostCalls-r.Summary.EstimatedCalls)
	}
	if *jsonOutput {
		var b []byte
		b, err = r.JSON()
		if err == nil {
			_, err = stdout.Write(b)
		}
	} else {
		err = human(stdout, r, *top)
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}

func compact(n int64) string {
	for _, unit := range []struct {
		size   int64
		suffix string
	}{{1e9, "B"}, {1e6, "M"}, {1e3, "k"}} {
		if n >= unit.size {
			v, digits := float64(n)/float64(unit.size), 0
			if v < 10 {
				digits = 2
			} else if v < 100 {
				digits = 1
			}
			s := strconv.FormatFloat(v, 'f', digits, 64)
			if digits > 0 {
				s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
			}
			return s + unit.suffix
		}
	}
	return strconv.FormatInt(n, 10)
}
func ratio(v *float64, percent bool) string {
	if v == nil {
		return "-"
	}
	if percent {
		return fmt.Sprintf("%.1f%%", *v*100)
	}
	return fmt.Sprintf("%.0f", *v)
}

// keepMode says which rows of a section --top leaves in the human output.
type keepMode int

const (
	keepAll    keepMode = iota // every row, in key order
	keepTop                    // the N rows with the most context, then a note counting the rest
	keepLatest                 // the last N rows (already in key order), with no note
)

func human(out io.Writer, r telemetry.Report, top int) error {
	w := tabwriter.NewWriter(out, 0, 4, 2, ' ', tabwriter.AlignRight)
	sections := []struct {
		name   string
		groups []telemetry.Group
		keep   keepMode
	}{
		{"Summary", []telemetry.Group{r.Summary}, keepAll},
		{"By role", r.ByRole, keepAll}, {"By model", r.ByModel, keepTop},
		{"By agent type", r.ByAgentType, keepTop}, {"By project", r.ByProject, keepTop},
		{"By source", r.BySource, keepAll}, {"By day", r.ByDay, keepLatest},
		{"By branch", r.ByBranch, keepTop}, {"By work", r.ByWork, keepTop}, {"By unit", r.ByUnit, keepTop},
	}
	first := true
	for _, section := range sections {
		if len(section.groups) == 0 { // by work and by unit exist only with --works
			continue
		}
		if !first {
			fmt.Fprintln(w)
		}
		first = false
		fmt.Fprintln(w, section.name)
		header := "Key\tCalls\tContext\tCache read\tCtx/out\tP5\tP50\tP90\tMax\tOutput\tCost\t"
		if r.Summary.EstimatedCalls > 0 {
			header += "Est. cost\t"
		}
		fmt.Fprintln(w, header)
		rows := append([]telemetry.Group(nil), section.groups...)
		cut := 0
		switch section.keep {
		case keepTop:
			sort.Slice(rows, func(i, j int) bool {
				if rows[i].ContextTokens == rows[j].ContextTokens {
					return rows[i].Key < rows[j].Key
				}
				return rows[i].ContextTokens > rows[j].ContextTokens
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
			cost := "n/a"
			if g.CostCalls > 0 && g.CostUSD != nil {
				cost = fmt.Sprintf("$%.2f (%d calls)", *g.CostUSD, g.CostCalls)
			}
			p := []string{"-", "-", "-", "-"}
			if d := g.ContextPerCallDistribution; d != nil {
				p = []string{compact(d.P5), compact(d.P50), compact(d.P90), compact(d.Max)}
			}
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t", g.Key, compact(g.Calls), compact(g.ContextTokens), ratio(g.CacheReadShare, true), ratio(g.ContextPerOutput, false), p[0], p[1], p[2], p[3], compact(g.Output), cost)
			if r.Summary.EstimatedCalls > 0 {
				estimate := "-"
				if g.EstimatedCalls > 0 && g.EstimatedCostUSD != nil {
					estimate = fmt.Sprintf("~$%.2f (%d calls)", *g.EstimatedCostUSD, g.EstimatedCalls)
				}
				fmt.Fprintf(w, "%s\t", estimate)
			}
			fmt.Fprintln(w)
		}
		if cut > 0 {
			fmt.Fprintf(w, "… and %d more\n", cut)
		}
	}
	if at := r.Attribution; at != nil {
		fmt.Fprintf(w, "\nContext on a branch that names a work: %s; a unit: %s (units with a figure: %d; work folders: %d)\n", share(at.WorkShare), share(at.UnitShare), at.Units, at.Works)
	}
	return w.Flush()
}

func share(v *float64) string { return ratio(v, true) }
