package telemetry

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// SpecCommit is a commit of the history of a spec: its hash and its committer
// time.
type SpecCommit struct {
	Hash string
	At   time.Time
}

// UnitClose is the commit that closed a unit of a work: the first one that
// wrote the unit as done in the spec of the work.
type UnitClose struct {
	Work, Unit string
	SpecCommit
}

// SpecHistory is what the history of the specs says about when each unit of
// each work was closed (trysm-productivity-4, trysm-productivity-5).
type SpecHistory struct {
	// Started is, for each work, the first commit that touched its spec.
	Started map[string]SpecCommit
	// Closed is one row for each unit that a spec ever wrote as done, sorted by
	// work, then by the time of its commit, then by unit.
	Closed []UnitClose
}

// ReadSpecHistory runs one read-only `git log -p` over the specs of the works
// of repo and reads from it when each unit was closed. It starts from HEAD, so
// a unit that only a branch outside HEAD closed is not in it.
func ReadSpecHistory(repo string) (SpecHistory, error) {
	out, err := git(repo, "log", "--no-color", "--no-renames", "-U0", "-p", "--format="+recordSep+"%H"+fieldSep+"%cI",
		"--", "docs/playbook/works/*/spec.md")
	if err != nil {
		return SpecHistory{}, err
	}
	return ParseSpecLog(out), nil
}

var (
	specHeader = regexp.MustCompile(`^diff --git a/docs/playbook/works/([^/]+)/spec\.md `)
	// A unit row of a table of units whose state cell starts with a word that
	// closes it: `| U3 | what | check | Done: ... |`.
	unitRow  = regexp.MustCompile(`^\+\|\s*(U[0-9]+[a-z]?)\s*\|(.*)$`)
	stateRow = regexp.MustCompile(`(?i)\|\s*(?:done|built|closed)\b`)
	// A bullet of a progress section that opens with the units it closes, an
	// optional date, and the word: `- U1, 2026-12-15: done on ...`,
	// `- U2 built on ...`, `- U10, U11 and U14 done on ...`.
	unitBullet = regexp.MustCompile(`(?i)^\+- (U[0-9]+[a-z]?(?:(?:,\s*|\s+and\s+|\s+to\s+)U[0-9]+[a-z]?)*),?(?:\s+[0-9]{4}-[0-9]{2}-[0-9]{2}[,:]?|:)?\s+(?:are\s+)?(?:done|built)\b`)
	unitID     = regexp.MustCompile(`U[0-9]+[a-z]?`)
)

// closedUnits says which units an added line of a spec writes as done: the unit
// of a table row whose state cell closes it, or the units a progress bullet
// opens with.
func closedUnits(added string) []string {
	if m := unitRow.FindStringSubmatch(added); m != nil {
		if stateRow.MatchString(m[2]) {
			return []string{m[1]}
		}
		return nil
	}
	if m := unitBullet.FindStringSubmatch(added); m != nil {
		return unitID.FindAllString(m[1], -1)
	}
	return nil
}

// ParseSpecLog reads `git log -p -U0 --format=<RS>%H<US>%cI` over the specs.
// A unit is closed by the first commit (by time, then by hash) that adds a
// line which writes it as done, whatever its table or progress section looks
// like; a later commit that edits the line does not move it.
func ParseSpecLog(out []byte) SpecHistory {
	h := SpecHistory{Started: map[string]SpecCommit{}}
	closed := map[[2]string]UnitClose{}
	earlier := func(a, b SpecCommit) bool {
		return a.At.Before(b.At) || a.At.Equal(b.At) && a.Hash < b.Hash
	}
	for _, record := range strings.Split(string(out), recordSep) {
		head, body, _ := strings.Cut(record, "\n")
		hash, iso, ok := strings.Cut(strings.TrimSpace(head), fieldSep)
		at, err := time.Parse(time.RFC3339, iso)
		if !ok || err != nil || hash == "" {
			continue
		}
		commit := SpecCommit{Hash: hash, At: at.UTC()}
		work := ""
		for _, line := range strings.Split(body, "\n") {
			if m := specHeader.FindStringSubmatch(line); m != nil {
				work = m[1]
				if old, seen := h.Started[work]; !seen || earlier(commit, old) {
					h.Started[work] = commit
				}
				continue
			}
			if strings.HasPrefix(line, "diff --git ") {
				work = "" // another file
				continue
			}
			if work == "" {
				continue
			}
			for _, unit := range closedUnits(line) {
				key := [2]string{work, unit}
				if old, seen := closed[key]; !seen || earlier(commit, old.SpecCommit) {
					closed[key] = UnitClose{Work: work, Unit: unit, SpecCommit: commit}
				}
			}
		}
	}
	for _, c := range closed {
		h.Closed = append(h.Closed, c)
	}
	sort.Slice(h.Closed, func(i, j int) bool {
		a, b := h.Closed[i], h.Closed[j]
		switch {
		case a.Work != b.Work:
			return a.Work < b.Work
		case !a.At.Equal(b.At):
			return a.At.Before(b.At)
		case a.Hash != b.Hash:
			return a.Hash < b.Hash
		}
		return unitLess(a.Unit, b.Unit)
	})
	return h
}

// unitLess orders `U2` before `U10` and `U6` before `U6b`.
func unitLess(a, b string) bool {
	na, sa := splitUnit(a)
	nb, sb := splitUnit(b)
	if na != nb {
		return na < nb
	}
	return sa < sb
}

func splitUnit(u string) (int, string) {
	rest := strings.TrimPrefix(u, "U")
	digits := len(rest) - len(strings.TrimLeft(rest, "0123456789"))
	n, _ := strconv.Atoi(rest[:digits])
	return n, rest[digits:]
}
