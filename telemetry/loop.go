package telemetry

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// DecisionRow is one row of a `decisions.md` table: its ID, the work whose
// folder holds it and its date. The text of the row is never kept.
type DecisionRow struct {
	ID   string `json:"id"`
	Work string `json:"work"`
	Date string `json:"date"`
}

// RuleRow is a decision row that a commit naming audit-learning added.
// NamesRuleFile says that its text names `CLAUDE.md` or `.claude/rules/`, the
// files where a rule of the loop lives; whether the row is one is for a person.
type RuleRow struct {
	DecisionRow
	NamesRuleFile bool `json:"names_rule_file"`
}

// LoopRule is a rule row with the rows of other works dated strictly after it,
// the places where its question could have come back.
type LoopRule struct {
	RuleRow
	LaterCount int      `json:"later_count"`
	Later      []string `json:"later"`
}

// LoopReport lists the rule rows, oldest first.
type LoopReport struct {
	Rules []LoopRule `json:"rules"`
}

// JSON is the stable JSON form of the report.
func (r LoopReport) JSON() ([]byte, error) {
	b, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}

const (
	// DecisionsGlob is where the work folders keep their decisions, from the
	// root of a repository.
	DecisionsGlob = "docs/playbook/works/*/decisions.md"
	worksDir      = "docs/playbook/works"
	loopPhrase    = "audit-learning"
)

var (
	rowPattern = regexp.MustCompile(`^\|\s*([A-Za-z0-9][A-Za-z0-9.-]*-[0-9]+)\s*\|\s*([0-9]{4}-[0-9]{2}-[0-9]{2})\s*\|`)
	ruleFiles  = []string{"CLAUDE.md", ".claude/rules/"}
)

// ReadAddedRows runs one read-only `git log` in repo over the commits whose
// message names audit-learning, and returns the rows they added.
func ReadAddedRows(repo string) ([]RuleRow, error) {
	out, err := git(repo, "-c", "core.quotePath=false", "log", "--fixed-strings", "--grep="+loopPhrase, "-p", "-U0",
		"--no-color", "--no-renames", "--format="+recordSep+"%H", "--", DecisionsGlob)
	if err != nil {
		return nil, err
	}
	return ParseAddedRows(out), nil
}

// ParseAddedRows reads `git log -p -U0 --format=<RS>%H` over decisions files.
// A row counts once, whatever number of commits add it, and a row that a commit
// only changed (a line removed and added under the same ID) is not an added one.
// The result is sorted by date, then ID.
func ParseAddedRows(out []byte) []RuleRow {
	var rows []RuleRow
	seen := map[string]bool{}
	for _, record := range strings.Split(string(out), recordSep) {
		var added []RuleRow
		removed := map[string]bool{}
		work := ""
		for _, line := range strings.Split(record, "\n") {
			switch {
			case strings.HasPrefix(line, "+++ "):
				work = workOf(strings.TrimPrefix(line, "+++ b/"))
			case strings.HasPrefix(line, "-|"):
				if m := rowPattern.FindStringSubmatch(line[1:]); m != nil {
					removed[m[1]] = true
				}
			case strings.HasPrefix(line, "+|"):
				if m := rowPattern.FindStringSubmatch(line[1:]); m != nil && work != "" {
					added = append(added, RuleRow{
						DecisionRow:   DecisionRow{ID: m[1], Work: work, Date: m[2]},
						NamesRuleFile: namesRuleFile(line),
					})
				}
			}
		}
		for _, row := range added {
			if !removed[row.ID] && !seen[row.ID] {
				seen[row.ID] = true
				rows = append(rows, row)
			}
		}
	}
	sortRows(rows)
	return rows
}

// workOf names the work of a path `docs/playbook/works/<work>/decisions.md`.
func workOf(path string) string {
	rest, ok := strings.CutPrefix(path, worksDir+"/")
	if !ok {
		return ""
	}
	work, file, ok := strings.Cut(rest, "/")
	if !ok || file != "decisions.md" {
		return ""
	}
	return work
}

func namesRuleFile(text string) bool {
	for _, name := range ruleFiles {
		if strings.Contains(text, name) {
			return true
		}
	}
	return false
}

func sortRows(rows []RuleRow) {
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Date == rows[j].Date {
			return rows[i].ID < rows[j].ID
		}
		return rows[i].Date < rows[j].Date
	})
}

// ReadDecisionRows reads every `<works>/<work>/decisions.md` for the ID and the
// date of each row. A folder without the file is skipped.
func ReadDecisionRows(works string) ([]DecisionRow, error) {
	entries, err := os.ReadDir(works)
	if err != nil {
		return nil, err
	}
	var rows []DecisionRow
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		b, err := os.ReadFile(filepath.Join(works, entry.Name(), "decisions.md"))
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("reading the decisions of %s: %w", entry.Name(), err)
		}
		for _, line := range strings.Split(string(b), "\n") {
			if m := rowPattern.FindStringSubmatch(line); m != nil {
				rows = append(rows, DecisionRow{ID: m[1], Work: entry.Name(), Date: m[2]})
			}
		}
	}
	return rows, nil
}

// BuildLoop pairs each rule row with the rows of other works dated strictly
// after it. A row of the same day is not after; a work in skip is left out both
// as the holder of a rule row and as a source of later rows.
func BuildLoop(added []RuleRow, rows []DecisionRow, skip []string) LoopReport {
	skipped := map[string]bool{}
	for _, work := range skip {
		skipped[work] = true
	}
	report := LoopReport{Rules: []LoopRule{}}
	for _, rule := range added {
		if skipped[rule.Work] {
			continue
		}
		later := []DecisionRow{}
		for _, row := range rows {
			if row.Work != rule.Work && !skipped[row.Work] && row.Date > rule.Date {
				later = append(later, row)
			}
		}
		sort.Slice(later, func(i, j int) bool {
			if later[i].Date == later[j].Date {
				return later[i].ID < later[j].ID
			}
			return later[i].Date < later[j].Date
		})
		ids := make([]string, len(later))
		for i, row := range later {
			ids[i] = row.ID
		}
		report.Rules = append(report.Rules, LoopRule{RuleRow: rule, LaterCount: len(ids), Later: ids})
	}
	return report
}
