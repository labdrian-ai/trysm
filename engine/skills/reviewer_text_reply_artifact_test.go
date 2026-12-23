package skills

// The second reply of the reviewer (reviewer-reads-specs U2): a report in text for a prompt with no
// hashes that does not ask for the JSON object, which define and close ask for. The first four lines of
// the delta, the diff review and its JSON, are pinned in role_agents_artifact_test.go.

import (
	"strings"
	"testing"
)

func TestReviewerDeltaSaysWhenAndHowItReportsInText(t *testing.T) {
	delta := roleDelta(t, skillsRepoRoot(t), "reviewer")
	if len(delta) <= 4 {
		t.Fatalf("the delta of reviewer has %d lines, so it says nothing of a report in text", len(delta))
	}
	added := strings.Join(delta[4:], "\n")
	for name, fragments := range map[string][]string{
		"which reply": {
			"the JSON object above when the prompt gives base, head and diff_sha256",
			"or asks for that object even with no hashes",
			"otherwise reply with a report in text",
		},
		"what the report replaces": {
			"replace the return envelope, the JSON object, the whole scope line above (its lens rows, the order to report every defect, the severities and the proof and causality rules) and the limit to one worktree path",
			"which becomes the project the prompt names plus the files the prompt names",
			"the project rules to check come in the brief, since you do not read CLAUDE.md",
		},
		"a spec with no diff": {
			"A spec with no diff: read the work's spec.md and decisions.md, the shared pages of the wiki and the code",
			"only what affects correctness, in these six points",
			"(1) a decision the spec does not carry or contradicts",
			"(2) a statement of a shared page or a project rule it contradicts",
			"(3) a false statement about the repository",
			"(4) a unit with no check that can be run, or whose check does not test its result",
			"(5) two statements that contradict each other, or a unit that needs what no unit builds",
			"(6) a statement on outside technology with no link and date, reported as not checked",
			"the number of its point, the line of the spec, what it contradicts, and how sure you are",
		},
		"a diff with no hashes": {
			"A diff with no hashes, in a file or in the prompt: read it against the spec, or against the request when there is no spec, and read the files it touches",
			"the gaps that affect correctness",
			"file and line, the failing case (input or state, then the wrong result), and how sure you are",
		},
		"both": {
			`write "no findings" when there are none`,
			`End the report in text with the list "Learned:", one line for each thing you learned about the project, or "Learned: none".`,
		},
	} {
		for _, fragment := range fragments {
			if !strings.Contains(added, fragment) {
				t.Errorf("%s: the delta of reviewer must say %q", name, fragment)
			}
		}
	}
	if strings.Contains(added, "docs/") || strings.Contains(added, "learned.md") {
		t.Errorf("the report in text must name no wiki path: the skills say where the caller writes Learned:\n%s", added)
	}
}

func TestReviewerDescriptionNamesTheTwoCasesOfTheReportInText(t *testing.T) {
	_, frontmatter, _ := agentFile(t, skillsRepoRoot(t), "reviewer")
	description := parseYAMLScalar(t, frontmatter, "description")
	for _, fragment := range []string{
		"returns one JSON object of findings",
		"With no hashes and no request for that object it returns a report in text",
		"a spec with no diff (send the work's name, the paths of its spec.md and decisions.md and the project rules)",
		"a diff file (send the spec's path, the file and the project rules)",
	} {
		if !strings.Contains(description, fragment) {
			t.Errorf("the description of reviewer must say %q; got %q", fragment, description)
		}
	}
}

func TestNoticeCreditsTheReportInTextOfTheReviewer(t *testing.T) {
	notice := readRepoFile(t, skillsRepoRoot(t), "NOTICE")
	want := "The report in text of the agent reviewer (agents/reviewer.md) is adapted\nfrom the agent reviewer of playbook v5.11.5 (MIT)"
	if !strings.Contains(notice, want) {
		t.Errorf("NOTICE does not say: %s", want)
	}
}
