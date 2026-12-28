package main

// The hooks on an edit of Codex, apply_patch, over the input recorded in U1b, and its stop (trysm-codex-19).

import (
	"encoding/json"
	"strings"
	"testing"
)

// cxFixture is the recorded hook input name, with set put over its fields.
func cxFixture(t *testing.T, name string, set map[string]any) string {
	t.Helper()
	var call map[string]any
	text := readRepositoryFile(t, "docs/playbook/works/trysm-codex/baseline/fixtures/"+name+".json")
	if err := json.Unmarshal([]byte(text), &call); err != nil {
		t.Fatal(err)
	}
	for k, v := range set {
		call[k] = v
	}
	data, err := json.Marshal(call)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// cxPatch is the recorded edit with body as the files of its patch; an empty body keeps the recorded one.
func cxPatch(t *testing.T, cwd, tool, body string) string {
	t.Helper()
	set := map[string]any{"cwd": cwd, "tool_name": tool}
	if body != "" {
		set["tool_input"] = map[string]any{"command": "*** Begin Patch\n" + body + "*** End Patch\n"}
	}
	return cxFixture(t, "pretooluse-apply-patch", set)
}

func TestTheApproveGuardDeniesAPatchThatWritesTheRecord(t *testing.T) {
	const record = "skills/x/.approval.json"
	for name, body := range map[string]string{
		"add":             "*** Add File: " + record + "\n+{}\n",
		"update":          "*** Update File: " + record + "\n@@\n-a\n+b\n",
		"move to":         "*** Update File: a.json\n*** Move to: " + record + "\n@@\n-a\n+b\n",
		"the second file": "*** Add File: note.txt\n+a note\n*** Add File: " + record + "\n+{}\n",
		"a dot after":     "*** Add File: a/.approval.json/.\n+{}\n",
		"another case":    "*** Add File: a/.Approval.JSON\n+{}\n",
		"a tab inside":    "*** Add File: a/.approval\t.json\n+{}\n",
		"a tab and ..":    "*** Add File: a/.approval.json/\t/..\n+{}\n",
		"cut short":       "*** Add File: " + record + "\n+{",
	} {
		reason := decodeGuardDenial(t, runGuardHook(cxPatch(t, "/repo", "apply_patch", body)))
		if !strings.Contains(reason, ".approval.json is the approval record") {
			t.Errorf("%s: reason = %q", name, reason)
		}
	}
}

func TestTheApproveGuardAllowsAPatchThatDoesNotWriteTheRecord(t *testing.T) {
	for name, body := range map[string]string{
		"the recorded patch":                    "",
		"delete alone":                          "*** Delete File: skills/x/.approval.json\n",
		"an added line that spells the header":  "*** Add File: doc.md\n+*** Add File: .approval.json\n+.approval.json\n",
		"a context line that spells the header": "*** Update File: doc.md\n@@\n *** Add File: .approval.json\n+x\n",
		"a name that ends in the record's":      "*** Add File: a.approval.json\n+{}\n",
	} {
		assertGuardSilent(t, name, runGuardHook(cxPatch(t, "/repo", "apply_patch", body)))
	}
	assertGuardSilent(t, "a tool of an MCP server", runGuardHook(cxPatch(t, "/repo", "mcp__x__apply_patch", "*** Add File: .approval.json\n+{}\n")))
}

func TestPreToolUseDeniesAPatchOfAPausedWorkflow(t *testing.T) {
	e := pausedEnv(t, "standalone-minimal")
	assertDenied(t, "the recorded patch", runGateArgs(gateArgs, cxPatch(t, e.repo, "apply_patch", ""), e.dir),
		"wf-1", "paused", "so apply_patch is denied")
	assertSilent(t, "a tool of an MCP server", runGateArgs(gateArgs, cxPatch(t, e.repo, "mcp__x__apply_patch", ""), e.dir))
}

func TestPreToolUseAllowsAPatchOfARunningWorkflow(t *testing.T) {
	e := newHookEnv(t)
	e.running(t, "proj-1", "wf-1", "standalone-minimal")
	assertSilent(t, "running", runGateArgs(gateArgs, cxPatch(t, e.repo, "apply_patch", ""), e.dir))
}

// The stop of Codex: the block it reads is the one of Claude Code, it says when a stop was already blocked, and a
// later turn of the session is not asked again.
func TestTheReviewStopHookReadsAStopOfCodex(t *testing.T) {
	s := newStopWorld(t)
	stop := func(active bool) (string, string, []int) {
		return runStopHook(s.hookDeps(), cxFixture(t, "stop", map[string]any{"cwd": s.root, "stop_hook_active": active}))
	}
	stdout, stderr, exits := stop(false)
	if want := blockLine(t, blockReasonOf(s.c3, s.head, reviewLine(s.head, s.c3))); stdout != want || stderr != "" || !equalInts(exits, []int{0}) {
		t.Fatalf("stdout = %q, stderr = %q, exits = %v; want %q", stdout, stderr, exits, want)
	}
	for name, active := range map[string]bool{"the continued stop": true, "the stop of a later turn": false} {
		stdout, stderr, exits = stop(active)
		if stdout != "" || stderr != "" || !equalInts(exits, []int{0}) {
			t.Errorf("%s: stdout = %q, stderr = %q, exits = %v; want silence", name, stdout, stderr, exits)
		}
	}
}
