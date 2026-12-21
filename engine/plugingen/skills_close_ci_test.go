package plugingen_test

import (
	"fmt"
	"strings"
	"testing"
)

// U3 of trysm-productivity: each call of a run of close carries the whole context of its session, so the cut is in
// the number of calls, not in what the run reads or prints (trysm-productivity-12). The steps of close are copied
// to the plugin as they are, so each is read in its source and in the plugin.

var closeStepsFiles = []string{"skills/close/references/steps.md", "plugins/trysm/skills/close/references/steps.md"}

// closeStep returns the one line of the steps that starts with the number n and a dot.
func closeStep(t *testing.T, rel string, n int) string {
	t.Helper()
	var found []string
	for _, line := range strings.Split(skillText(t, rel), "\n") {
		if strings.HasPrefix(line, fmt.Sprintf("%d. ", n)) {
			found = append(found, line)
		}
	}
	if len(found) != 1 {
		t.Fatalf("%s holds %d lines that start with %q, want 1", rel, len(found), fmt.Sprintf("%d. ", n))
	}
	return found[0]
}

// The eight steps keep their numbers and the two sentences that the new text is written beside.
func TestTheCloseStepsKeepTheirNumbersAndWords(t *testing.T) {
	for _, rel := range closeStepsFiles {
		for n := 1; n <= 8; n++ {
			closeStep(t, rel, n)
		}
		if text := skillText(t, rel); strings.Contains(text, "\n9. ") {
			t.Errorf("%s holds a ninth step", rel)
		}
		if step := closeStep(t, rel, 1); !strings.Contains(step, "Report what fails and stop until it passes.") {
			t.Errorf("step 1 of %s lost %q", rel, "Report what fails and stop until it passes.")
		}
		if step := closeStep(t, rel, 5); !strings.Contains(step, "fix what it lists") {
			t.Errorf("step 5 of %s lost %q", rel, "fix what it lists")
		}
	}
}

// A run reads the files of a step with one command that prints several of them, with the lines a quote needs, and
// sends independent calls in one message. The paragraph is the first thing under the title, before step 1, so a
// run reads it before it makes a call.
func TestTheCloseStepsReadInBatches(t *testing.T) {
	const title = "# Steps of `close`\n"
	const want = "Each call of this session carries the whole context read so far, so make fewer calls (trysm-productivity-12). " +
		"Read the files of a step with ONE command that prints several of them with `file:line:` prefixes, " +
		"`awk '{ printf \"%s:%d: %s\\n\", FILENAME, FNR, $0 }' f1 f2 ...`, over quoted paths that Glob or an earlier result listed; " +
		"if its output is cut or it ends with an error, read what it did not print with the Read tool. " +
		"Send independent calls in ONE message (several tool calls in one turn)."
	for _, rel := range closeStepsFiles {
		text := skillText(t, rel)
		if !strings.HasPrefix(text, title+"\n"+want+"\n\n1. ") {
			t.Errorf("%s does not hold the paragraph %q between its title and step 1", rel, want)
		}
	}
}

// A run waits for the checks of a pull request with one call that blocks until they end, not with a call for each
// look. The text names the command, the limit of the Bash tool, and what to do when the call stops before the checks
// end, when no check has started, after a merge, and when gh is not there.
func TestTheCloseStepsWaitForCIInOneCall(t *testing.T) {
	for _, rel := range closeStepsFiles {
		step := closeStep(t, rel, 1)
		for _, want := range []string{
			"Report what fails and stop until it passes. When the check includes the checks of a pull request that are still running, " +
				"wait for them with ONE call that blocks until they end, not with a call for each look: ",
			"`gh pr checks <n> --watch --interval 30 > /dev/null 2>&1; echo \"exit=$?\"; gh pr checks <n>`, " +
				"with the Bash tool's `timeout` at 600000, its limit of 10 minutes.",
			"It prints `exit=0` and the final state of every check when they all pass, and `exit=1` with the failed ones when one fails.",
			"When the call stops before the checks end there is no `exit=` line: run the same command once more with " +
				"`run_in_background` set, which has no limit, and read its output when the session is told it ended.",
			"When `gh` prints `no checks reported`, the run has not started yet: run the command once more.",
			"After a merge or a push to `main`, find the run with `gh run list --commit <sha> --json databaseId,name,status` " +
				"and wait for it with `gh run watch <id> --exit-status --interval 30 > /dev/null 2>&1; echo \"exit=$?\"; " +
				"gh run view <id> --json conclusion,jobs --jq '.conclusion, (.jobs[] | .conclusion + \" \" + .name)'`.",
			"When `gh` is not installed or the project is not on GitHub, say that the checks could not be read.",
		} {
			if !strings.Contains(step, want) {
				t.Errorf("step 1 of %s does not hold %q", rel, want)
			}
		}
		// Plain `gh run view <id>` printed 105 lines on a finished run of main, 83 of them its 27 annotations (u3-ci-watch.md).
		if strings.Contains(step, "gh run view <id>`") {
			t.Errorf("step 1 of %s names the plain `gh run view <id>`, whose output is mostly annotations", rel)
		}
		if !strings.HasSuffix(step, "say that the checks could not be read.") {
			t.Errorf("step 1 of %s does not end with the case of a missing gh", rel)
		}
	}
}

// The check of the wiki runs once, after the last change to the wiki of steps 3 and 4, and again only after a fix.
func TestTheCloseStepsRunTheWikiCheckOnce(t *testing.T) {
	const want = "Run it once, after the last change to the wiki of steps 3 and 4, and run it again only after fixing what it listed."
	for _, rel := range closeStepsFiles {
		step := closeStep(t, rel, 5)
		if !strings.HasSuffix(step, "and fix what it lists. "+want) {
			t.Errorf("step 5 of %s does not end with %q after the fix it asks for", rel, want)
		}
	}
}

// The commands the text tells a run to type are none of those that the owner's hook denies (cat, sed, grep, find,
// ls), nor rg, which a plugin install does not guarantee. A command is the first word of what a code span holds and
// of each part of it split at `;`, `|` and `&&`; the text of the steps must hold awk and gh, so the check is not
// made over a text that names no command.
func TestTheCloseStepsNameNoDeniedCommand(t *testing.T) {
	denied := map[string]bool{"cat": true, "sed": true, "grep": true, "find": true, "ls": true, "rg": true}
	for _, rel := range closeStepsFiles {
		text := skillText(t, rel)
		spans := strings.Split(text, "`")
		commands := map[string]bool{}
		for i := 1; i < len(spans); i += 2 { // the odd parts are inside backticks
			for _, part := range strings.FieldsFunc(strings.NewReplacer("&&", ";", "|", ";").Replace(spans[i]), func(r rune) bool { return r == ';' }) {
				if words := strings.Fields(part); len(words) > 0 {
					commands[words[0]] = true
				}
			}
		}
		for _, need := range []string{"awk", "gh"} {
			if !commands[need] {
				t.Errorf("%s names no command %s in a code span", rel, need)
			}
		}
		for name := range denied {
			if commands[name] {
				t.Errorf("%s tells to run %s, which the owner's hook denies or a plugin install does not guarantee", rel, name)
			}
		}
	}
}
