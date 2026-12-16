package telemetry

import (
	"os"
	"regexp"
	"sort"
	"strings"
)

// noneKey is the key of the calls that no work or unit owns, and of a call whose
// log line carries no branch.
const noneKey = "(none)"

var unitSuffix = regexp.MustCompile(`^-u([0-9]+)$`)

// ReadWorks lists the work folders of dir (docs/playbook/works): the names a
// branch may hold. Files and hidden folders are not works.
func ReadWorks(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var works []string
	for _, e := range entries {
		if e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
			works = append(works, e.Name())
		}
	}
	sort.Strings(works)
	return works, nil
}

// attribute says which work and unit a branch belongs to. A branch names a work
// when what follows its first slash (the whole name when it has none) is the
// work's folder name, or starts with it and a dash: `feat/telemetry-u2`,
// `docs/trysm-cleanup-close`. The longest folder name wins. It names a unit
// when nothing but `-uN` follows the work. work is empty when no folder fits,
// and unit is then empty too; unit is "<work>-uN" otherwise.
func attribute(branch string, works []string) (work, unit string) {
	rest := branch
	if i := strings.Index(branch, "/"); i >= 0 {
		rest = branch[i+1:]
	}
	for _, w := range works {
		if len(w) > len(work) && (rest == w || strings.HasPrefix(rest, w+"-")) {
			work = w
		}
	}
	if work == "" {
		return "", ""
	}
	if m := unitSuffix.FindStringSubmatch(rest[len(work):]); m != nil {
		unit = work + "-u" + m[1]
	}
	return work, unit
}
