package main

import (
	"flag"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/labdrian-ai/labdrian-sdd-overlay/telemetry"
)

func runSkills(args []string, stdout, stderr io.Writer, home string) int {
	fs := flag.NewFlagSet("skills", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var roots, projects, skills []string
	fs.Func("claude-root", "", func(v string) error { roots = append(roots, v); return nil })
	fs.Func("project", "", func(v string) error { projects = append(projects, v); return nil })
	fs.Func("skill", "", func(v string) error { skills = append(skills, v); return nil })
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
	if len(skills) == 0 {
		skills = []string{"audit", "close"}
	}
	a := telemetry.NewSkillRunAggregator(skills, since)
	kept, read, err := readCalls(roots, projects, home, stderr, a.Add)
	if err != nil {
		return 1
	}
	fmt.Fprintf(stderr, "skills: calls=%d of %d\n", kept, read)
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
		err = humanSkills(stdout, report)
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}

func humanSkills(out io.Writer, r telemetry.SkillRunReport) error {
	w := tabwriter.NewWriter(out, 0, 4, 2, ' ', tabwriter.AlignRight)
	since := r.Since
	if since == "" {
		since = "the start of the logs"
	}
	fmt.Fprintf(w, "Runs of a skill since %s: from the call that loads it to the end of its session, %d minutes of silence, or the next skill\n", since, int(telemetry.SkillRunGap/time.Minute))
	fmt.Fprintln(w, "Skill\tRuns\tCalls\tContext\tContext/run\tSub ctx\tSub share\t")
	for _, s := range r.Skills {
		fmt.Fprintf(w, "%s\t%d\t%s\t%s\t%s\t%s\t%s\t\n", s.Skill, s.Runs, compact(s.Usage.Calls), compact(s.Usage.Context), perUnit(s.Usage.Context, s.Runs), compact(s.Sub.Context), percent(s.Sub.Context, s.Usage.Context))
	}
	if len(r.Runs) > 0 {
		fmt.Fprintln(w, "\nStarted\tSkill\tMinutes\tEnd\tCalls\tContext\tSub ctx\tQuestions\tExplorers\t")
		for _, run := range r.Runs {
			var explorers []string
			for _, e := range run.Explorers {
				explorers = append(explorers, fmt.Sprintf("%s %s", e.Agent, compact(e.Context)))
			}
			fmt.Fprintf(w, "%s\t%s\t%d\t%s\t%s\t%s\t%s\t%d\t%s\t\n", run.Started[:16], run.Skill, run.Minutes, run.End, compact(run.Usage.Calls),
				compact(run.Usage.Context), compact(run.Sub.Context), run.Usage.Asks, strings.Join(explorers, "; "))
		}
	}
	return w.Flush()
}
