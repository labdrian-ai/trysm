package telemetry

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// riskLine is the lens row of the second, blind launch that a commit with a
// risk item asks for (`skills/role-chain/SKILL.md`).
const riskLine = "risk-line"

// CommitInfo is what a commit says about its review: when it was made and
// whether its `Risk:` trailer names an item.
type CommitInfo struct {
	At       time.Time
	RiskKind string // "items", "none" or "" when the commit has no Risk trailer
}

// Risk kinds of a commit.
const (
	riskItems = "items"
	riskNone  = "none"
)

// ReadCommits runs one read-only `git log` from HEAD and returns, for each
// commit, its time and the kind of its last `Risk:` trailer, keyed by full hash.
// The text of a trailer is not kept.
func ReadCommits(repo string) (map[string]CommitInfo, error) {
	out, err := git(repo, "log", "--format="+recordSep+"%H"+fieldSep+"%cI"+fieldSep+"%B")
	if err != nil {
		return nil, err
	}
	return ParseCommitLog(out), nil
}

// ParseCommitLog reads `git log --format=<RS>%H<US>%cI<US>%B`.
func ParseCommitLog(out []byte) map[string]CommitInfo {
	commits := map[string]CommitInfo{}
	for _, record := range strings.Split(string(out), recordSep) {
		fields := strings.SplitN(record, fieldSep, 3)
		if len(fields) != 3 {
			continue
		}
		at, err := time.Parse(time.RFC3339, strings.TrimSpace(fields[1]))
		hash := strings.TrimSpace(fields[0])
		if err != nil || hash == "" {
			continue
		}
		info := CommitInfo{At: at.UTC()}
		for _, line := range strings.Split(fields[2], "\n") {
			if value, ok := strings.CutPrefix(line, "Risk:"); ok {
				info.RiskKind = riskItems
				if strings.EqualFold(strings.TrimSpace(value), "none") {
					info.RiskKind = riskNone
				}
			}
		}
		commits[hash] = info
	}
	return commits
}

// SeverityCounts counts findings by severity, with every known key present and
// "other" for a value outside the set.
type SeverityCounts map[string]int64

func newSeverityCounts() SeverityCounts {
	c := SeverityCounts{}
	for _, s := range severities {
		c[s] = 0
	}
	return c
}

func (c SeverityCounts) add(severity string) { bump(c, severities, severity) }

func (c SeverityCounts) total() (n int64) {
	for _, v := range c {
		n += v
	}
	return n
}

// severe is the BLOCKER and CRITICAL findings.
func (c SeverityCounts) severe() int64 { return c["BLOCKER"] + c["CRITICAL"] }

// LaunchRow is one reviewed commit: the launches stored for its head, the
// findings of the launches that are not blind (Main) and of the blind ones,
// and the findings of the blind launches whose file no finding of a main
// launch names (OnlyBlind). Head is the first 12 characters of the hash.
type LaunchRow struct {
	Head      string         `json:"head"`
	Feature   string         `json:"feature"`
	Date      string         `json:"date"`
	Launches  int            `json:"launches"`
	Blind     int            `json:"blind_launches"`
	Main      SeverityCounts `json:"main_findings"`
	BlindSev  SeverityCounts `json:"blind_findings"`
	OnlyBlind SeverityCounts `json:"only_blind_findings"`
}

// LaunchTotals sums the rows of one kind of commit.
type LaunchTotals struct {
	Heads          int            `json:"heads"`
	Launches       int            `json:"launches"`
	WithBlind      int            `json:"heads_with_blind_launch"`
	Blind          int            `json:"blind_launches"`
	Main           SeverityCounts `json:"main_findings"`
	BlindSev       SeverityCounts `json:"blind_findings"`
	OnlyBlind      SeverityCounts `json:"only_blind_findings"`
	HeadsOnlyBlind int            `json:"heads_with_only_blind_findings"`
	HeadsOnlySev   int            `json:"heads_with_only_blind_severe_findings"`
}

func newLaunchTotals() LaunchTotals {
	return LaunchTotals{Main: newSeverityCounts(), BlindSev: newSeverityCounts(), OnlyBlind: newSeverityCounts()}
}

// LaunchReport is the review evidence of the commits made on or after Since:
// the commits with a risk item, which ask for a blind launch, one row each, and
// the sums for the commits with no risk item and with no trailer. Unknown counts
// the heads that the history no longer holds, and Before the heads of commits
// older than Since.
type LaunchReport struct {
	Since     string       `json:"since"`
	Unknown   int          `json:"heads_not_in_history"`
	Before    int          `json:"heads_before_since"`
	Items     LaunchTotals `json:"risk_items"`
	None      LaunchTotals `json:"risk_none"`
	NoTrailer LaunchTotals `json:"no_risk_trailer"`
	Rows      []LaunchRow  `json:"commits_with_risk_items"`
}

// JSON returns indented JSON terminated by a newline.
func (r LaunchReport) JSON() ([]byte, error) {
	b, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}

// launchFile decodes what a launch needs: the head it reviewed, the rows it
// was sent, and the severity and file of each finding. The claim, the proofs and
// the rest of a location are never decoded, and the file is compared in memory
// and never printed.
type launchFile struct {
	Binding struct {
		Head string `json:"head"`
	} `json:"binding"`
	Rows  []string `json:"rows"`
	Reply struct {
		Findings []struct {
			Severity string `json:"severity"`
			Location string `json:"location"`
		} `json:"findings"`
	} `json:"reply"`
}

type launch struct {
	feature  string
	blind    bool
	severity []string
	files    []string
}

// locationFile is the part of a finding's location before the first colon.
func locationFile(location string) string {
	file, _, _ := strings.Cut(strings.TrimSpace(location), ":")
	return file
}

// ReadLaunches groups the stored results of root (the review-results folder)
// by the head they reviewed and joins each head with its commit. A launch is
// blind when its rows hold `risk-line`. A finding of a blind launch is only
// the blind launch's when no finding of a main launch of the same head names
// the same file. Only the commits made on or after since are reported.
func ReadLaunches(root string, commits map[string]CommitInfo, since time.Time) (LaunchReport, error) {
	features, err := os.ReadDir(root)
	if err != nil {
		return LaunchReport{}, err
	}
	byHead := map[string][]launch{}
	for _, dir := range features {
		if !dir.IsDir() {
			continue
		}
		files, err := os.ReadDir(filepath.Join(root, dir.Name()))
		if err != nil {
			continue
		}
		for _, file := range files {
			if file.IsDir() || !resultName.MatchString(file.Name()) {
				continue
			}
			b, err := os.ReadFile(filepath.Join(root, dir.Name(), file.Name()))
			var f launchFile
			if err != nil || json.Unmarshal(b, &f) != nil || f.Binding.Head == "" {
				continue
			}
			l := launch{feature: dir.Name()}
			for _, row := range f.Rows {
				l.blind = l.blind || row == riskLine
			}
			for _, finding := range f.Reply.Findings {
				l.severity = append(l.severity, finding.Severity)
				l.files = append(l.files, locationFile(finding.Location))
			}
			byHead[f.Binding.Head] = append(byHead[f.Binding.Head], l)
		}
	}
	r := LaunchReport{Items: newLaunchTotals(), None: newLaunchTotals(), NoTrailer: newLaunchTotals(), Rows: []LaunchRow{}}
	if !since.IsZero() {
		r.Since = since.Format("2006-01-02")
	}
	heads := make([]string, 0, len(byHead))
	for head := range byHead {
		heads = append(heads, head)
	}
	sort.Strings(heads)
	for _, head := range heads {
		info, ok := commits[head]
		switch {
		case !ok:
			r.Unknown++
			continue
		case info.At.Before(since):
			r.Before++
			continue
		}
		row := buildLaunchRow(head, info, byHead[head])
		totals := &r.NoTrailer
		switch info.RiskKind {
		case riskItems:
			totals = &r.Items
			r.Rows = append(r.Rows, row)
		case riskNone:
			totals = &r.None
		}
		totals.add(row)
	}
	sort.SliceStable(r.Rows, func(i, j int) bool {
		if r.Rows[i].Date != r.Rows[j].Date {
			return r.Rows[i].Date < r.Rows[j].Date
		}
		return r.Rows[i].Head < r.Rows[j].Head
	})
	return r, nil
}

func buildLaunchRow(head string, info CommitInfo, launches []launch) LaunchRow {
	row := LaunchRow{Head: head[:min(12, len(head))], Date: info.At.Format("2006-01-02"), Launches: len(launches),
		Main: newSeverityCounts(), BlindSev: newSeverityCounts(), OnlyBlind: newSeverityCounts()}
	mainFiles := map[string]bool{}
	for _, l := range launches {
		if !l.blind {
			for _, f := range l.files {
				mainFiles[f] = true
			}
		}
	}
	// The launches of a head come from a directory walk in name order, so the
	// feature is the first one that stored a launch for it.
	row.Feature = launches[0].feature
	for _, l := range launches {
		if l.blind {
			row.Blind++
		}
		for i, severity := range l.severity {
			switch {
			case !l.blind:
				row.Main.add(severity)
			default:
				row.BlindSev.add(severity)
				if !mainFiles[l.files[i]] {
					row.OnlyBlind.add(severity)
				}
			}
		}
	}
	return row
}

func (t *LaunchTotals) add(row LaunchRow) {
	t.Heads++
	t.Launches += row.Launches
	t.Blind += row.Blind
	if row.Blind > 0 {
		t.WithBlind++
	}
	for _, pair := range []struct{ to, from SeverityCounts }{{t.Main, row.Main}, {t.BlindSev, row.BlindSev}, {t.OnlyBlind, row.OnlyBlind}} {
		for severity, n := range pair.from {
			pair.to[severity] += n
		}
	}
	if row.OnlyBlind.total() > 0 {
		t.HeadsOnlyBlind++
	}
	if row.OnlyBlind.severe() > 0 {
		t.HeadsOnlySev++
	}
}
