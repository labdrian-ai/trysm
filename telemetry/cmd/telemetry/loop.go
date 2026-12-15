package main

import (
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"text/tabwriter"

	"github.com/labdrian-ai/labdrian-sdd-overlay/telemetry"
)

// readAddedRows is the git reader; a test replaces it to run without a repository.
var readAddedRows = telemetry.ReadAddedRows

// workList is a repeatable flag.
type workList []string

func (w *workList) String() string     { return strings.Join(*w, ",") }
func (w *workList) Set(v string) error { *w = append(*w, v); return nil }

func runLoop(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("loop", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	repo := fs.String("repo", ".", "")
	jsonOutput := fs.Bool("json", false, "")
	ids := fs.Bool("ids", false, "")
	var skip workList
	fs.Var(&skip, "skip-work", "")
	if fs.Parse(args) != nil || fs.NArg() != 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	rows, err := telemetry.ReadDecisionRows(filepath.Join(*repo, "docs", "playbook", "works"))
	if err != nil {
		fmt.Fprintf(stderr, "loop: %v\n", err)
		return 1
	}
	added, err := readAddedRows(*repo)
	if err != nil {
		fmt.Fprintf(stderr, "loop: %v\n", err)
		return 1
	}
	report := telemetry.BuildLoop(added, rows, skip)
	fmt.Fprintf(stderr, "loop: rule_rows=%d decision_rows=%d\n", len(report.Rules), len(rows))
	if *jsonOutput {
		var b []byte
		if b, err = report.JSON(); err == nil {
			_, err = stdout.Write(b)
		}
	} else {
		err = humanLoop(stdout, report, *ids)
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}

// humanLoop prints one line per rule row. With ids it adds the IDs of the later
// rows; the text of a row is never printed.
func humanLoop(out io.Writer, r telemetry.LoopReport, ids bool) error {
	w := tabwriter.NewWriter(out, 0, 4, 2, ' ', tabwriter.AlignRight)
	fmt.Fprintln(w, "Rows added by a commit that names audit-learning")
	header := "Row\tWork\tDate\tNames a rule file\tLater rows\t"
	if ids {
		header += "IDs\t"
	}
	fmt.Fprintln(w, header)
	for _, rule := range r.Rules {
		names := "no"
		if rule.NamesRuleFile {
			names = "yes"
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%d\t", rule.ID, rule.Work, rule.Date, names, rule.LaterCount)
		if ids {
			fmt.Fprintf(w, "%s\t", strings.Join(rule.Later, " "))
		}
		fmt.Fprintln(w)
	}
	return w.Flush()
}
