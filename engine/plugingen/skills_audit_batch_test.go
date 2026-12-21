package plugingen_test

import (
	"strings"
	"testing"
)

// U2 of trysm-productivity: each call of an explorer of audit carries the whole context of its session, so the
// cut is in the number of calls, not in what the explorer reads or returns (trysm-productivity-12). The agent file
// and the steps of audit are copied to the plugin as they are, so each is read in its source and in the plugin.

var auditorFiles = []string{"agents/auditor.md", "plugins/trysm/agents/auditor.md"}

var auditStepsFiles = []string{"skills/audit/references/steps.md", "plugins/trysm/skills/audit/references/steps.md"}

// What an explorer reads, returns and may do stays as it was: the cut is fewer calls, not less reading.
func TestTheAuditExplorerKeepsWhatItReadsAndReturns(t *testing.T) {
	for _, rel := range auditorFiles {
		text := skillText(t, rel)
		for _, want := range []string{
			"Follow the steps of the brief, reading the files as files. Run only commands that read.",
			"Return findings only. A finding between two sources gives both quotes, each with its file and line.",
			`When nothing is found, say "no findings". Do not invent findings to have some.`,
			"You change no file and ask the owner nothing.",
		} {
			if !strings.Contains(text, want) {
				t.Errorf("%s does not hold %q", rel, want)
			}
		}
	}
	for _, rel := range auditStepsFiles {
		text := skillText(t, rel)
		want := "asks for findings in this form: a finding between two sources with both quotes, each with file and line; " +
			"a finding of one source with its quote, file and line, and the number or the limit."
		if !strings.Contains(text, want) {
			t.Errorf("%s does not hold the form of the findings %q", rel, want)
		}
	}
}

// An explorer reads the files of its part with one command that prints several of them, with the lines a finding
// quotes, and sends independent calls in one message; the brief of step 2 says the same two things. The command
// is not one of those that the owner's hook denies, so the text names none of them as the way to read. The
// command only gets paths that were listed, and quoted; what it did not print (output cut, or an error that
// stops it) is read with the Read tool; the search is the Grep tool, which a plugin install has, and not `rg`,
// which it does not (19436891c2da-3/F1, F2, F4).
func TestTheAuditExplorerReadsInBatches(t *testing.T) {
	for _, rel := range auditorFiles {
		text := skillText(t, rel)
		for _, want := range []string{
			`awk '{ printf "%s:%d: %s\n", FILENAME, FNR, $0 }' f1 f2 ...`,
			"Read the files of your part with ONE command that prints several of them with `file:line:` prefixes",
			"read the whole part before you check anything",
			"List files with the Glob tool",
			"only quoted paths that Glob or an earlier result listed, never a guessed one",
			"if its output is cut or it ends with an error, read what it did not print with the Read tool",
			"one Grep tool call of several patterns joined by `|`, escaping the special characters of a statement that must match as text",
			"Send independent calls in ONE message (several tool calls in one turn)",
		} {
			if !strings.Contains(text, want) {
				t.Errorf("%s does not hold %q", rel, want)
			}
		}
		if strings.Contains(text, "`rg`") {
			t.Errorf("%s names `rg`, which a plugin install does not guarantee", rel)
		}
		for _, denied := range []string{"`cat`", "`sed`", "`grep`", "`find`", "`ls`"} {
			if strings.Contains(text, denied) {
				t.Errorf("%s names %s, which the owner's hook denies as a command", rel, denied)
			}
		}
	}
	for _, rel := range auditStepsFiles {
		var step string
		for _, line := range strings.Split(skillText(t, rel), "\n") {
			if strings.HasPrefix(line, "2. **Explore.**") {
				step = line
			}
		}
		if step == "" {
			t.Fatalf("%s holds no step 2", rel)
		}
		want := "Each brief also says: read the files of the part with one command that prints several of them with " +
			"`file:line:` prefixes, and send independent calls in one message."
		if !strings.Contains(step, want) {
			t.Errorf("step 2 of %s does not hold %q", rel, want)
		}
	}
}
