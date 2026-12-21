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
// look. The text names the command, the limit of the Bash tool, and ends with the case of a missing gh. What the
// command prints, what to do when it stops, when no check has started and after a push to main are the tests below.
func TestTheCloseStepsWaitForCIInOneCall(t *testing.T) {
	for _, rel := range closeStepsFiles {
		step := closeStep(t, rel, 1)
		for _, want := range []string{
			"Report what fails and stop until it passes. When the check includes the checks of a pull request that are still running, " +
				"wait for them with ONE call that blocks until they end, not with a call for each look: ",
			"`gh pr checks <n> --watch --interval 30 > /dev/null 2>&1; echo \"exit=$?\"; gh pr checks <n>`, " +
				"with the Bash tool's `timeout` at 600000, its limit of 10 minutes.",
			"It prints `exit=0` and the final state of every check when they all pass, and `exit=1` ",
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

// After a push to main the run to wait for is the one named CI: a push starts other workflows too (u3-ci-watch.md,
// section c, three runs), and right after it the list can hold none, which is said once more and then reported
// (e0ea9543fbc0-2/F1, e0ea9543fbc0-3/F2).
func TestTheCloseStepsTakeTheRunNamedCIAfterAPush(t *testing.T) {
	for _, rel := range closeStepsFiles {
		step := closeStep(t, rel, 1)
		for _, want := range []string{
			"After a merge or a push to `main`, find the run with `gh run list --commit <sha> --json databaseId,name,status`, " +
				"take the one named `CI` (the commit also starts other workflows), " +
				"and wait for it with `gh run watch <id> --exit-status --interval 30 > /dev/null 2>&1; echo \"exit=$?\"; " +
				"gh run view <id> --json conclusion,jobs --jq '.conclusion, (.jobs[] | .conclusion + \" \" + .name)'`.",
			"When that list is empty because no run has started, run it once more after the next call of another task, " +
				"and if it is still empty say that no run has started.",
		} {
			if !strings.Contains(step, want) {
				t.Errorf("step 1 of %s does not hold %q", rel, want)
			}
		}
	}
}

// The retry for `no checks reported` is bounded: once more, then say that no check has started and stop, and not an
// open "run again" that brings back a call for each look (e0ea9543fbc0-3/F1).
func TestTheCloseStepsBoundTheRetryOfNoChecksReported(t *testing.T) {
	for _, rel := range closeStepsFiles {
		step := closeStep(t, rel, 1)
		want := "When `gh` prints `no checks reported`, the run has not started yet: run the command once more; " +
			"when it prints that again, say that no check has started and stop."
		if !strings.Contains(step, want) {
			t.Errorf("step 1 of %s does not hold %q", rel, want)
		}
		if strings.Contains(step, "run the command once more.") {
			t.Errorf("step 1 of %s leaves an open retry: %q", rel, "run the command once more.")
		}
	}
}

// What `exit=1` means is said as far as it is known: a check failed or gh could not read the checks, and what is
// printed after it says which. The background run claims what the tool's description says, that it keeps running
// until the command ends, and no limit, and it is the same command run again, not a resumed watch
// (e0ea9543fbc0-2/F2, e0ea9543fbc0-3/F4).
func TestTheCloseStepsClaimOnlyWhatIsKnownOfExitOneAndTheBackgroundRun(t *testing.T) {
	for _, rel := range closeStepsFiles {
		step := closeStep(t, rel, 1)
		for _, want := range []string{
			"and `exit=1` when a check failed or `gh` could not read the checks; the table or the error printed after it says which.",
			"When the call stops before the checks end there is no `exit=` line: run the same command again in the background, " +
				"with `run_in_background` set, which keeps it running until the command ends, " +
				"and read its output when the session is told it ended.",
		} {
			if !strings.Contains(step, want) {
				t.Errorf("step 1 of %s does not hold %q", rel, want)
			}
		}
		for _, claim := range []string{"has no limit", "with the failed ones", "resum"} {
			if strings.Contains(step, claim) {
				t.Errorf("step 1 of %s still claims %q, which was not run", rel, claim)
			}
		}
	}
}

// The record says exactly what ran: the live watch with no redirect on checks that were still running, and the
// exact command of step 1 only on checks that had ended, so the exact text on running checks is still to be run; the
// first run of section b has no saved output, and "Not verified" lists what the new text of step 1 says and no run
// showed (e0ea9543fbc0-2/F3, e0ea9543fbc0-3/F3, e0ea9543fbc0-3/F5).
func TestTheRecordOfU3SaysExactlyWhatRan(t *testing.T) {
	const rel = "docs/playbook/works/trysm-productivity/u3-ci-watch.md"
	text := skillText(t, rel)
	for _, want := range []string{
		"the live run of `gh pr checks 859 --watch --interval 10` with no redirect to `/dev/null`, on checks that were still running (section a)",
		"the exact command of step 1, with `--interval 30` and the redirect, on checks that had ended (section b)",
		"the same command live on the running checks of the pull request #859 after the push of `1a083580` (section d)",
		"The output of that first run was not saved; the output below is from a repeat of the command a few minutes later",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("%s does not hold %q", rel, want)
		}
	}
	for _, claim := range []string{"the sections below hold it", "is the same as the first run printed"} {
		if strings.Contains(text, claim) {
			t.Errorf("%s still says %q, which the record does not show", rel, claim)
		}
	}
	_, notVerified, found := strings.Cut(text, "\n## Not verified\n")
	if !found {
		t.Fatalf("%s holds no section Not verified", rel)
	}
	for _, want := range []string{
		"The exact command of step 1 ran live on running checks once, on the pull request #859 (section d), and they all passed",
		"The retry that stops after a second `no checks reported` was not run: the second call found the checks",
		"An empty list of `gh run list --commit <sha>` because no run has started was not reproduced",
		"`exit=1` was run only for `gh run watch --exit-status` on a finished failed run",
		"that `run_in_background` keeps the command running until it ends are what the descriptions of the tool say",
	} {
		if !strings.Contains(notVerified, want) {
			t.Errorf("the section Not verified of %s does not hold %q", rel, want)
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
