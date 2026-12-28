package main

// The hooks on an agent launch over the launches of Codex CLI recorded in U1b (trysm-codex-8, -17): the builder
// guard, its command in the plugin for Codex, and gate-task.

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/brand"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/settings"
)

const (
	cxSpec  = "Build it.\nSpec: docs/playbook/works/f/spec.md, U1"
	cxToken = "c2ltdWxhdGVkLWNpcGhlcnRleHQ="
)

var cxFixtures = []string{"v1-plain", "v1-encrypted", "v1-code-mode", "v2-plain", "v2-encrypted", "v2-no-field"}

// cxCall is the recorded launch name, in the repository at cwd, with set put over its arguments; a nil value
// takes the argument out.
func cxCall(t *testing.T, name, cwd string, set map[string]any) string {
	t.Helper()
	var call map[string]any
	text := readRepositoryFile(t, "docs/playbook/works/trysm-codex/baseline/fixtures/pretooluse-spawn-"+name+".json")
	if err := json.Unmarshal([]byte(text), &call); err != nil {
		t.Fatal(err)
	}
	call["cwd"] = cwd
	input := call["tool_input"].(map[string]any)
	for k, v := range set {
		if v == nil {
			delete(input, k)
		} else {
			input[k] = v
		}
	}
	data, err := json.Marshal(call)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

type cxReply struct {
	SystemMessage      string `json:"systemMessage"`
	HookSpecificOutput struct {
		PermissionDecision       string         `json:"permissionDecision"`
		PermissionDecisionReason string         `json:"permissionDecisionReason"`
		UpdatedInput             map[string]any `json:"updatedInput"`
	} `json:"hookSpecificOutput"`
}

func cxDecode(t *testing.T, name, out string) cxReply {
	t.Helper()
	var r cxReply
	if err := json.Unmarshal([]byte(out), &r); err != nil {
		t.Fatalf("%s: printed %q, want one JSON object: %v", name, out, err)
	}
	return r
}

// cxDenied requires a denial whose reason holds part and names nothing of Claude Code.
func cxDenied(t *testing.T, name, out, part string) {
	t.Helper()
	got := cxDecode(t, name, out).HookSpecificOutput
	if got.PermissionDecision != "deny" || !strings.Contains(got.PermissionDecisionReason, part) {
		t.Fatalf("%s: answered %+v, want a deny whose reason holds %q", name, got, part)
	}
	for _, of := range []string{"/" + brand.Name + ":", brand.Name + ":builder", "subagent_type", "Agent call"} {
		if strings.Contains(got.PermissionDecisionReason, of) {
			t.Errorf("%s: the reason names %q: %s", name, of, got.PermissionDecisionReason)
		}
	}
}

// cxWarned requires a launch that goes on with the warning of a brief nobody read.
func cxWarned(t *testing.T, name, out string) {
	t.Helper()
	got := cxDecode(t, name, out)
	if got.HookSpecificOutput.PermissionDecision != "" {
		t.Fatalf("%s: answered %q, want a warning alone", name, out)
	}
	for _, part := range []string{"could not read the brief", "stops by itself", `no "Spec:" line`} {
		if !strings.Contains(got.SystemMessage, part) {
			t.Errorf("%s: the warning %q does not say %q", name, got.SystemMessage, part)
		}
	}
}

func TestTheBuilderGuardHoldsALaunchOfCodexToTheSpecLine(t *testing.T) {
	root := bgBareRepo(t)
	plugin := settings.PluginHookFlag
	for _, name := range cxFixtures {
		run := bgRun(cxCall(t, name, root, nil), plugin)
		if name == "v2-encrypted" {
			cxWarned(t, name, run.stdout)
		} else {
			cxDenied(t, name, run.stdout, `the prompt cites no unit`)
			cxDenied(t, name, run.stdout, "$"+brand.Name+":define")
		}
		if name != "v2-encrypted" && name != "v1-encrypted" {
			assertGuardSilent(t, name+" cited", bgRun(cxCall(t, name, root, map[string]any{"message": cxSpec}), plugin))
		}
	}
	// A namespace of the user's, and white space around the name.
	configured := strings.Replace(cxCall(t, "v2-plain", root, nil), "collaborationspawn_agent", "my_agentsspawn_agent", 1)
	cxDenied(t, "a configured namespace", bgRun(configured, plugin).stdout, "cites no unit")
	cxDenied(t, "white space", bgRun(cxCall(t, "v1-plain", root, map[string]any{"agent_type": " trysm-builder\n"}), plugin).stdout, "cites no unit")
	cxDenied(t, "without --plugin", bgRun(cxCall(t, "v1-plain", root, nil)).stdout, "cites no unit")

	mcp := strings.Replace(cxCall(t, "v1-plain", root, nil), `"spawn_agent"`, `"mcp__x__spawn_agent"`, 1)
	assertGuardSilent(t, "a tool of an MCP server", bgRun(mcp, plugin))
	for _, agent := range []any{"trysm-reviewer", "builder", brand.Name + ":builder", "default", nil} {
		for _, name := range []string{"v1-plain", "v2-encrypted"} {
			assertGuardSilent(t, "another agent", bgRun(cxCall(t, name, root, map[string]any{"agent_type": agent}), plugin))
		}
	}
}

// The first version may carry its text in items: the builder never starts unless one of them cites a unit.
func TestTheBuilderGuardReadsTheItemsOfAFirstVersionLaunch(t *testing.T) {
	root := bgBareRepo(t)
	call := func(items ...map[string]any) string {
		return cxCall(t, "v1-plain", root, map[string]any{"message": nil, "items": items})
	}
	text := func(s string) map[string]any { return map[string]any{"type": "text", "text": s} }
	cxDenied(t, "no citation", bgRun(call(text("Build it.")), settings.PluginHookFlag).stdout, "cites no unit")
	cxDenied(t, "no text", bgRun(call(map[string]any{"type": "skill", "name": "s"}), settings.PluginHookFlag).stdout, "cites no unit")
	assertGuardSilent(t, "cited", bgRun(call(text("Build it."), text("Spec: docs/playbook/works/f/spec.md, U1")), settings.PluginHookFlag))
}

func TestTheBuilderGuardDeniesALaunchOfCodexOverTheBound(t *testing.T) {
	cut := `{"tool_name":"spawn_agent","tool_input":{"message":"` + strings.Repeat("a", 4194304)
	cxDenied(t, "over the bound", bgRun(cut, settings.PluginHookFlag).stdout, "4194304 bytes")
}

// cxGate is what gate-task answers to stdin, as the plugin runs it for the minimalism contract.
func cxGate(stdin, instructions string) string {
	var out, errBuf bytes.Buffer
	read := func(string) ([]byte, error) {
		return []byte("---\napplies_to_phases: [builder]\ninjection_point: \"## Skills to load before work\"\n---\n# C\n"), nil
	}
	var block func(string) string
	if instructions != "" {
		block = func(string) string { return instructions }
	}
	gateTaskCore([]string{settings.PluginHookFlag, "--contract-file", "/c.md", "--contract-path", "/plugin/c.md"},
		strings.NewReader(stdin), &out, &errBuf, read, block)
	return out.String()
}

func TestGateTaskRewritesTheMessageOfALaunchOfCodexAlone(t *testing.T) {
	root := bgBareRepo(t)
	for _, name := range cxFixtures {
		stdin := cxCall(t, name, root, map[string]any{"reasoning_effort": "low"})
		out := cxGate(stdin, "")
		if name == "v2-encrypted" {
			if got := cxGate(stdin, "BLOCK"); out != "{}\n" || got != "{}\n" {
				t.Errorf("%s: answered %q and %q, want {}", name, out, got)
			}
			continue
		}
		var call map[string]any
		if err := json.Unmarshal([]byte(stdin), &call); err != nil {
			t.Fatal(err)
		}
		want := call["tool_input"].(map[string]any)
		got := cxDecode(t, name, out).HookSpecificOutput.UpdatedInput
		message, _ := got["message"].(string)
		if !strings.HasPrefix(message, want["message"].(string)) || !strings.Contains(message, "/plugin/c.md") {
			t.Errorf("%s: message = %q, want the message with the contract", name, message)
		}
		want["message"] = message
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: updatedInput = %v, want %v", name, got, want)
		}
	}
	// The memory instructions block reaches every agent, the contract only the builder of the plugin.
	out := cxGate(cxCall(t, "v1-plain", root, map[string]any{"agent_type": "trysm-reviewer"}), "BLOCK")
	message, _ := cxDecode(t, "reviewer", out).HookSpecificOutput.UpdatedInput["message"].(string)
	if !strings.Contains(message, "BLOCK") || strings.Contains(message, "/plugin/c.md") {
		t.Errorf("another agent of the plugin got %q, want the block and no contract", message)
	}
	items := cxCall(t, "v1-plain", root, map[string]any{"message": nil, "items": []any{map[string]any{"type": "text", "text": "x"}}})
	if got := cxGate(items, "BLOCK"); got != "{}\n" {
		t.Errorf("a launch with items: answered %q, want {}", got)
	}
}

// The matcher of the hooks selects a tool of an MCP server named like a launch too: every hook on a launch
// lets it through, whatever its arguments and its size (trysm-codex-18).
func TestAToolOfAnMCPServerIsLeftAloneByEveryHookOnALaunch(t *testing.T) {
	root := bgBareRepo(t)
	for name, agent := range map[string]string{"the builder of Claude Code": brand.Name + ":builder", "no agent": ""} {
		data, err := json.Marshal(map[string]any{"cwd": root, "tool_name": "mcp__x__spawn_agent", "tool_input": map[string]any{
			"prompt": "do it", "subagent_type": agent, "description": "d", "repo": "r", "timeout": 5}})
		if err != nil {
			t.Fatal(err)
		}
		if got := cxGate(string(data), "BLOCK"); got != "{}\n" {
			t.Errorf("%s: gate-task answered %q, want {}", name, got)
		}
		assertGuardSilent(t, name, bgRun(string(data), settings.PluginHookFlag))
	}
	cut := `{"tool_name":"mcp__x__spawn_agent","tool_input":{"message":"` + strings.Repeat("a", 4194304)
	assertGuardSilent(t, "over the bound", bgRun(cut, settings.PluginHookFlag))
}

// The first version ignores a task_name, so one word with it is still a brief with no Spec line.
func TestTheBuilderGuardDeniesAOneWordFirstVersionLaunchWithATaskName(t *testing.T) {
	stdin := cxCall(t, "v1-plain", bgBareRepo(t), map[string]any{"task_name": "kid", "message": "implement-the-widget"})
	cxDenied(t, "a stray task_name", bgRun(stdin, settings.PluginHookFlag).stdout, "cites no unit")
}

func cxGuardCommand(t *testing.T) string {
	t.Helper()
	_, data, err := settings.CodexPluginHooks()
	if err != nil {
		t.Fatal(err)
	}
	var file struct {
		Hooks map[string][]struct {
			Hooks []struct{ Command string }
		}
	}
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatal(err)
	}
	for _, entry := range file.Hooks["PreToolUse"] {
		for _, h := range entry.Hooks {
			if strings.Contains(h.Command, settings.BuilderGuardIdentity) {
				return h.Command
			}
		}
	}
	t.Fatal("no hook of the plugin for Codex runs the builder guard")
	return ""
}

// With an engine that fails, a launch of the builder is denied whatever its message, and no other launch is,
// one the builder itself makes included.
func TestTheCodexBuilderGuardHookDeniesTheBuilderWhenTheEngineFails(t *testing.T) {
	command := cxGuardCommand(t)
	root := bgBareRepo(t)
	data := t.TempDir()
	if err := os.MkdirAll(filepath.Join(data, "bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(data, "bin", brand.EngineBinaryName), []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	// Codex writes one line, with its own agent_type first when a subagent calls.
	line := func(tool, caller, input string) string {
		return `{"session_id":"s","turn_id":"t",` + caller + `"cwd":"/w","hook_event_name":"PreToolUse","tool_name":"` + tool +
			`","tool_input":` + input + `,"tool_use_id":"u"}`
	}
	const byBuilder = `"agent_id":"a","agent_type":"trysm-builder",`
	cases := map[string]struct {
		stdin  string
		denied bool
	}{
		"v2 builder":                {line("collaborationspawn_agent", "", `{"agent_type":"trysm-builder","message":"x y"}`), true},
		"white space":               {line("spawn_agent", "", `{"message":"x","agent_type":" \n trysm-builder\t "}`), true},
		"another agent":             {line("spawn_agent", "", `{"agent_type":"trysm-reviewer","message":"x"}`), false},
		"another agent, by builder": {line("spawn_agent", byBuilder, `{"agent_type":"trysm-reviewer","message":"x"}`), false},
		"no agent_type, by builder": {line("spawn_agent", byBuilder, `{"message":"x"}`), false},
		"a longer name":             {line("spawn_agent", "", `{"agent_type":"trysm-builder-2"}`), false},
		"a message that quotes it":  {line("spawn_agent", "", `{"message":"\"agent_type\":\"trysm-builder\""}`), false},
		"a tool of an MCP server":   {line("mcp__x__spawn_agent", "", `{"agent_type":"trysm-builder"}`), false},
	}
	for _, name := range cxFixtures {
		cases["recorded "+name] = struct {
			stdin  string
			denied bool
		}{cxCall(t, name, root, nil), true}
	}
	// The hook calls no program that the one of the Claude Code plugin does not, and runs with no timeout.
	path := t.TempDir()
	for _, tool := range []string{"cat", "grep"} {
		found, err := exec.LookPath(tool)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(found, filepath.Join(path, tool)); err != nil {
			t.Fatal(err)
		}
	}
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Fatal(err)
	}
	for name, c := range cases {
		cmd := exec.Command(sh, "-c", command)
		cmd.Dir = root
		cmd.Env = []string{"PATH=" + path, "HOME=" + t.TempDir(), "GIT_SSH_COMMAND=false",
			"CLAUDE_PLUGIN_DATA=" + data, "CLAUDE_PLUGIN_ROOT=" + t.TempDir()}
		cmd.Stdin = strings.NewReader(c.stdin)
		var stdout strings.Builder
		cmd.Stdout = &stdout
		if err := cmd.Run(); err != nil {
			t.Fatalf("%s: the hook ended with %v, want exit 0", name, err)
		}
		if !c.denied {
			if stdout.String() != "" {
				t.Errorf("%s: the hook printed %q, want nothing", name, stdout.String())
			}
			continue
		}
		cxDenied(t, name, stdout.String(), "the guard could not run")
		if !strings.Contains(stdout.String(), brand.Name+"-builder was not launched") {
			t.Errorf("%s: the reason does not name the builder of Codex: %s", name, stdout.String())
		}
	}
}
