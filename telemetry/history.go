package telemetry

import (
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
)

// ResultRef names one review result a fix commit answers: the short hash of the
// reviewed head and the number of the result (`<head>-<n>` in a trailer).
type ResultRef struct{ Head, N string }

// FixCommit is a commit with a Review-Fix trailer. Heads holds the distinct
// results the trailer names; the finding ids are not kept.
type FixCommit struct {
	Hash, Date string
	Heads      []ResultRef
}

// History is what git says about the review results: the date each file was
// first added, keyed by "<feature>/<file>", and the fix commits.
type History struct {
	FirstSeen map[string]string
	Fixes     []FixCommit
}

const (
	recordSep = "\x1e"
	fieldSep  = "\x1f"
)

// resultPrefixes are the folders that held review results: the current one and
// the legacy one that edd-rename moved. A file keeps the date of its first add
// under either, since a rename shows as an add under the new name.
var resultPrefixes = []string{"edd/review-results/", "odd/review-results/"}

// ReadHistory runs two read-only `git log` queries in repo. It needs no network
// and writes nothing; GIT_OPTIONAL_LOCKS=0 keeps git from refreshing the index.
func ReadHistory(repo string) (History, error) {
	added, err := git(repo, "-c", "core.quotePath=false", "log", "--no-renames", "--diff-filter=A", "--name-only",
		"--format="+recordSep+"%as", "--", "edd/review-results", "odd/review-results")
	if err != nil {
		return History{}, err
	}
	fixes, err := git(repo, "log", "--grep=^Review-Fix:", "--format="+recordSep+"%H"+fieldSep+"%as"+fieldSep+"%B")
	if err != nil {
		return History{}, err
	}
	return History{FirstSeen: ParseFirstSeen(added), Fixes: ParseFixLog(fixes)}, nil
}

func git(repo string, args ...string) ([]byte, error) {
	cmd := exec.Command("git", append([]string{"-C", repo}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_OPTIONAL_LOCKS=0")
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git log in the repository failed: %w", err)
	}
	return out, nil
}

// ParseFirstSeen reads `git log --name-only --format=<RS>%as`: a record is a
// date, a blank line and the added paths. It keeps the earliest date of each
// path under the results folders, keyed by the path below them.
func ParseFirstSeen(out []byte) map[string]string {
	first := map[string]string{}
	for _, record := range strings.Split(string(out), recordSep) {
		lines := strings.Split(record, "\n")
		date := strings.TrimSpace(lines[0])
		if date == "" {
			continue
		}
		for _, line := range lines[1:] {
			line = strings.TrimSpace(line)
			for _, prefix := range resultPrefixes {
				if key, ok := strings.CutPrefix(line, prefix); ok {
					if old, seen := first[key]; !seen || date < old {
						first[key] = date
					}
				}
			}
		}
	}
	return first
}

var trailerRef = regexp.MustCompile(`^([0-9a-f]{7,40})-([0-9]+)(?:/|$)`)

// ParseFixLog reads `git log --format=<RS>%H<US>%as<US>%B` for the commits with
// a Review-Fix line. A commit counts once, whatever number of such lines it has;
// a token that is not `<head>-<n>/<id>` names no result and is ignored.
func ParseFixLog(out []byte) []FixCommit {
	var fixes []FixCommit
	for _, record := range strings.Split(string(out), recordSep) {
		fields := strings.SplitN(record, fieldSep, 3)
		if len(fields) != 3 {
			continue
		}
		fix := FixCommit{Hash: strings.TrimSpace(fields[0]), Date: strings.TrimSpace(fields[1])}
		isFix, seen := false, map[ResultRef]bool{}
		for _, line := range strings.Split(fields[2], "\n") {
			list, ok := strings.CutPrefix(line, "Review-Fix:")
			if !ok {
				continue
			}
			isFix = true
			for _, token := range strings.Split(list, ",") {
				if m := trailerRef.FindStringSubmatch(strings.TrimSpace(token)); m != nil {
					if ref := (ResultRef{Head: m[1], N: m[2]}); !seen[ref] {
						seen[ref] = true
						fix.Heads = append(fix.Heads, ref)
					}
				}
			}
		}
		if isFix && fix.Hash != "" {
			fixes = append(fixes, fix)
		}
	}
	return fixes
}
