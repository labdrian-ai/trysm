package telemetry

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// The categories of a finding and of a verifier verdict. A value outside its
// set is counted as "other", so a report can only print these keys and never
// text taken from a result file.
var (
	severities      = []string{"BLOCKER", "CRITICAL", "WARNING", "SUGGESTION"}
	evidenceClasses = []string{"deterministic", "inferential"}
	causes          = []string{"introduced", "worsened", "behavior-activated", "pre-existing", "unknown"}
	verdictResults  = []string{"reproduced", "not-reproduced", "not-run"}
)

const (
	otherKey     = "other"
	undatedKey   = "(undated)"
	unknownFeat  = "(unknown)"
	fixRoundCap  = 2 // the cap of fix rounds of skills/role-chain/references/rounds.md
	resultSuffix = ".json"
)

var (
	resultName   = regexp.MustCompile(`^([0-9a-f]{12})-([0-9]+)\.json$`)
	verifierName = regexp.MustCompile(`^[0-9a-f]{12}-[0-9]+\.verifier\.json$`)
)

// ReviewTotals counts the review results of one group: findings by severity,
// evidence class and cause, and the verdicts of the verifier. Every known key
// is present, with 0, so the shape does not depend on the data; "other" appears
// only when a value outside the known set was read.
type ReviewTotals struct {
	Results             int64            `json:"results"`
	ResultsWithFindings int64            `json:"results_with_findings"`
	Findings            int64            `json:"findings"`
	Severity            map[string]int64 `json:"severity"`
	Evidence            map[string]int64 `json:"evidence"`
	Cause               map[string]int64 `json:"cause"`
	VerifierReplies     int64            `json:"verifier_replies"`
	Verdicts            map[string]int64 `json:"verdicts"`
}

// ReviewGroup is one dimension key and its review counts.
type ReviewGroup struct {
	Key string `json:"key"`
	ReviewTotals
}

// FixGroup counts the fix commits of one feature by round.
type FixGroup struct {
	Key     string           `json:"key"`
	Commits int64            `json:"commits"`
	ByRound map[string]int64 `json:"by_round"`
}

// FixReport counts the commits with a Review-Fix trailer. A commit is in round
// 1 when the results it names reviewed no fix commit, and in round 1 + the
// highest round of the fix commits it names otherwise. OverCap counts the
// commits past the cap of two rounds. Since is the date of the first such
// commit: no earlier round carries the trailer.
type FixReport struct {
	Commits   int64            `json:"commits"`
	Since     string           `json:"since,omitempty"`
	ByRound   map[string]int64 `json:"by_round"`
	OverCap   int64            `json:"over_cap"`
	ByFeature []FixGroup       `json:"by_feature"`
}

// ReviewReport holds the review counts and nothing else: no finding text, no
// location, no command, no output and no file path.
type ReviewReport struct {
	Summary   ReviewGroup   `json:"summary"`
	ByFeature []ReviewGroup `json:"by_feature"`
	ByMonth   []ReviewGroup `json:"by_month"`
	Fixes     FixReport     `json:"fixes"`
}

// JSON returns indented JSON terminated by a newline.
func (r ReviewReport) JSON() ([]byte, error) {
	b, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}

// ReviewStats counts the files read under the results root. OtherFiles are the
// files that are neither a result nor a verifier reply (sweeps, exemptions,
// sweeper and polisher records); UnreadableFiles could not be read or decoded
// and count nowhere else.
type ReviewStats struct {
	Results, VerifierReplies, OtherFiles, UnreadableFiles int64
}

func newTotals() ReviewTotals {
	counts := func(keys []string) map[string]int64 {
		m := make(map[string]int64, len(keys))
		for _, k := range keys {
			m[k] = 0
		}
		return m
	}
	return ReviewTotals{
		Severity: counts(severities), Evidence: counts(evidenceClasses),
		Cause: counts(causes), Verdicts: counts(verdictResults),
	}
}

// bump counts value under its key when the set knows it, and under "other" when not.
func bump(counts map[string]int64, known []string, value string) {
	for _, k := range known {
		if k == value {
			counts[k]++
			return
		}
	}
	counts[otherKey]++
}

type reviewAcc struct{ totals ReviewTotals }

func (a *reviewAcc) init() {
	if a.totals.Severity == nil {
		a.totals = newTotals()
	}
}

// resultFile and verifierFile decode only the categories; the claim, the
// location and the proofs of a finding, and the command and output of a
// verdict, are never decoded.
type resultFile struct {
	Reply struct {
		Findings []struct {
			Severity          string `json:"severity"`
			EvidenceClass     string `json:"evidence_class"`
			CausalDisposition string `json:"causal_disposition"`
		} `json:"findings"`
	} `json:"reply"`
}

type verifierFile struct {
	Verdicts []struct {
		Result string `json:"result"`
	} `json:"verdicts"`
}

// addResult counts one decoded result.
func (a *reviewAcc) addResult(r resultFile) {
	a.init()
	t := &a.totals
	t.Results++
	if len(r.Reply.Findings) > 0 {
		t.ResultsWithFindings++
	}
	for _, f := range r.Reply.Findings {
		t.Findings++
		bump(t.Severity, severities, f.Severity)
		bump(t.Evidence, evidenceClasses, f.EvidenceClass)
		bump(t.Cause, causes, f.CausalDisposition)
	}
}

func (a *reviewAcc) addVerifier(v verifierFile) {
	a.init()
	a.totals.VerifierReplies++
	for _, d := range v.Verdicts {
		bump(a.totals.Verdicts, verdictResults, d.Result)
	}
}

// ReadReviews counts the results under root, the review-results folder with one
// folder per feature, and joins them with the history of the repository: the
// month of a file is the month of the first commit that added it, and the
// Review-Fix commits give the rounds. Files are opened read-only and visited in
// lexical order, so unchanged input gives byte-identical output.
func ReadReviews(root string, h History) (ReviewReport, ReviewStats, error) {
	var stats ReviewStats
	entries, err := os.ReadDir(root)
	if err != nil {
		return ReviewReport{}, stats, err
	}
	var summary reviewAcc
	byFeature, byMonth := map[string]*reviewAcc{}, map[string]*reviewAcc{}
	featureOf := map[string]string{} // "<head12>-<n>" -> feature
	groupOf := func(m map[string]*reviewAcc, key string) *reviewAcc {
		if m[key] == nil {
			m[key] = &reviewAcc{}
		}
		return m[key]
	}
	for _, dir := range entries {
		if !dir.IsDir() {
			continue
		}
		feature := dir.Name()
		files, err := os.ReadDir(filepath.Join(root, feature))
		if err != nil {
			stats.UnreadableFiles++
			continue
		}
		for _, file := range files {
			name := file.Name()
			isResult, isVerifier := resultName.MatchString(name), verifierName.MatchString(name)
			if file.IsDir() || !(isResult || isVerifier) {
				stats.OtherFiles++
				continue
			}
			b, err := os.ReadFile(filepath.Join(root, feature, name))
			if err != nil {
				stats.UnreadableFiles++
				continue
			}
			month := undatedKey
			if date := h.FirstSeen[feature+"/"+name]; len(date) >= 7 {
				month = date[:7]
			}
			accs := []*reviewAcc{&summary, groupOf(byFeature, feature), groupOf(byMonth, month)}
			if isResult {
				var r resultFile
				if json.Unmarshal(b, &r) != nil {
					stats.UnreadableFiles++
					continue
				}
				stats.Results++
				featureOf[strings.TrimSuffix(name, resultSuffix)] = feature
				for _, a := range accs {
					a.addResult(r)
				}
			} else {
				var v verifierFile
				if json.Unmarshal(b, &v) != nil {
					stats.UnreadableFiles++
					continue
				}
				stats.VerifierReplies++
				for _, a := range accs {
					a.addVerifier(v)
				}
			}
		}
	}
	summary.init()
	report := ReviewReport{
		Summary:   ReviewGroup{Key: "all", ReviewTotals: summary.totals},
		ByFeature: reviewGroups(byFeature),
		ByMonth:   reviewGroups(byMonth),
		Fixes:     buildFixReport(h.Fixes, featureOf),
	}
	return report, stats, nil
}

func reviewGroups(m map[string]*reviewAcc) []ReviewGroup {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	groups := make([]ReviewGroup, 0, len(keys))
	for _, k := range keys {
		m[k].init()
		groups = append(groups, ReviewGroup{Key: k, ReviewTotals: m[k].totals})
	}
	return groups
}

// featureOfResult finds the feature of the result a trailer names. The trailer
// holds the head as the commit's short hash, 12 characters in practice, so a
// longer one is cut and a shorter one matches the first result it prefixes.
func featureOfResult(featureOf map[string]string, ref ResultRef) string {
	head := ref.Head
	if len(head) > 12 {
		head = head[:12]
	}
	if f, ok := featureOf[head+"-"+ref.N]; ok {
		return f
	}
	if len(head) < 12 {
		keys := make([]string, 0, len(featureOf))
		for k := range featureOf {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			if strings.HasPrefix(k, head) && strings.HasSuffix(k, "-"+ref.N) {
				return featureOf[k]
			}
		}
	}
	return ""
}

// buildFixReport gives each fix commit its round and its features. A commit
// that names results of several features counts once in each of them.
func buildFixReport(fixes []FixCommit, featureOf map[string]string) FixReport {
	report := FixReport{ByRound: map[string]int64{}, ByFeature: []FixGroup{}}
	rounds := make([]int, len(fixes))
	var round func(i int, seen map[int]bool) int
	round = func(i int, seen map[int]bool) int {
		if rounds[i] > 0 {
			return rounds[i]
		}
		if seen[i] { // a cycle cannot happen in git; this keeps a malformed input finite
			return 1
		}
		seen[i] = true
		best := 0
		for _, ref := range fixes[i].Heads {
			for j := range fixes {
				if j != i && len(ref.Head) >= 7 && strings.HasPrefix(fixes[j].Hash, ref.Head) {
					if r := round(j, seen); r > best {
						best = r
					}
				}
			}
		}
		rounds[i] = best + 1
		return rounds[i]
	}
	groups := map[string]*FixGroup{}
	for i, fix := range fixes {
		r := round(i, map[int]bool{})
		key := strconv.Itoa(r)
		report.Commits++
		report.ByRound[key]++
		if r > fixRoundCap {
			report.OverCap++
		}
		if report.Since == "" || (fix.Date != "" && fix.Date < report.Since) {
			report.Since = fix.Date
		}
		features := map[string]bool{}
		for _, ref := range fix.Heads {
			if f := featureOfResult(featureOf, ref); f != "" {
				features[f] = true
			}
		}
		if len(features) == 0 {
			features[unknownFeat] = true
		}
		for f := range features {
			if groups[f] == nil {
				groups[f] = &FixGroup{Key: f, ByRound: map[string]int64{}}
			}
			groups[f].Commits++
			groups[f].ByRound[key]++
		}
	}
	keys := make([]string, 0, len(groups))
	for k := range groups {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		report.ByFeature = append(report.ByFeature, *groups[k])
	}
	return report
}
