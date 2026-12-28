package hookwire_test

// The launch of an agent in Codex CLI, in both its versions (trysm-codex-17, -18): what is read of it, and what is
// given back when it is rewritten.

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/hookwire"
)

// spawnInput is the hook input of a launch with tool name tool and arguments input.
func spawnInput(t *testing.T, tool string, input map[string]any) []byte {
	t.Helper()
	data, err := json.Marshal(map[string]any{"cwd": "/w", "tool_name": tool, "tool_input": input})
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// The launches recorded in U1b.
func TestARecordedLaunchOfCodexIsRead(t *testing.T) {
	const cipher = "c2ltdWxhdGVkLWNpcGhlcnRleHQ="
	for name, c := range map[string]struct {
		message            string
		second, unreadable bool
	}{
		"v1-plain":     {"Build the widget.", false, false},
		"v1-encrypted": {cipher, false, false},
		"v1-code-mode": {"Build the widget.", false, false},
		"v2-plain":     {"Build the widget.", true, false},
		"v2-encrypted": {cipher, true, true},
		"v2-no-field":  {"Build the widget.", true, false},
	} {
		data, err := os.ReadFile(filepath.Join("..", "..", "docs", "playbook", "works", "trysm-codex", "baseline", "fixtures", "pretooluse-spawn-"+name+".json"))
		if err != nil {
			t.Fatal(err)
		}
		call, err := hookwire.DecodeAgentCall(data)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if call.Spawn == nil || call.SubagentType != "trysm-builder" || call.Prompt != c.message || call.Cwd != "/baseline/work" {
			t.Errorf("%s: read %+v", name, call)
			continue
		}
		if call.Spawn.SecondVersion != c.second || call.Unreadable() != c.unreadable || call.Rewritable() == c.unreadable {
			t.Errorf("%s: second %v, unreadable %v, rewritable %v", name, call.Spawn.SecondVersion, call.Unreadable(), call.Rewritable())
		}
	}
}

func TestWhichToolsAreALaunchOfCodex(t *testing.T) {
	input := map[string]any{"agent_type": " \ttrysm-builder\n", "message": "m", "subagent_type": "other", "prompt": "other"}
	for tool, want := range map[string]bool{
		"spawn_agent": true, "collaborationspawn_agent": true, "my_agentsspawn_agent": true,
		"mcp__x__spawn_agent": false, "Agent": false, "spawn_agents": false,
	} {
		call, err := hookwire.DecodeAgentCall(spawnInput(t, tool, input))
		if err != nil {
			t.Fatalf("%s: %v", tool, err)
		}
		if got := call.Spawn != nil; got != want {
			t.Errorf("%s: a launch of Codex = %v, want %v", tool, got, want)
		}
		if want && (call.SubagentType != "trysm-builder" || call.Prompt != "m") {
			t.Errorf("%s: read %+v", tool, call)
		}
		// A tool of an MCP server is no launch at all: nothing of it is read, so no hook judges or rewrites it.
		if strings.HasPrefix(tool, "mcp__") {
			if !reflect.DeepEqual(call, hookwire.AgentCall{}) {
				t.Errorf("%s: read %+v, want an empty call", tool, call)
			}
		} else if !want && (call.SubagentType != "other" || call.Prompt != "other") {
			t.Errorf("%s: read %+v, want the fields of the Agent tool", tool, call)
		}
	}
}

// The version is told by the name of the tool: the first ignores a task_name (trysm-codex-18).
func TestTheVersionOfALaunchIsToldByTheNameOfItsTool(t *testing.T) {
	for tool, second := range map[string]bool{"spawn_agent": false, "collaborationspawn_agent": true, "my_agentsspawn_agent": true} {
		for _, input := range []map[string]any{{"message": "word"}, {"message": "word", "task_name": "kid"}} {
			call, err := hookwire.DecodeAgentCall(spawnInput(t, tool, input))
			if err != nil {
				t.Fatalf("%s: %v", tool, err)
			}
			if call.Spawn.SecondVersion != second || call.Unreadable() != second {
				t.Errorf("%s %v: second %v, unreadable %v, want %v", tool, input, call.Spawn.SecondVersion, call.Unreadable(), second)
			}
		}
	}
}

// Over the bound a tool of an MCP server is still left alone, and every other call is still refused.
func TestACallOverTheBoundIsRefusedUnlessItIsOfAnMCPTool(t *testing.T) {
	for tool, refused := range map[string]bool{"mcp__x__spawn_agent": false, "Agent": true, "spawn_agent": true} {
		cut := `{"tool_name":"` + tool + `","tool_input":{"message":"` + strings.Repeat("a", hookwire.MaxAgentCallBytes)
		call, err := hookwire.DecodeAgentCall([]byte(cut))
		if errors.Is(err, hookwire.ErrTooLarge) != refused || (!refused && (err != nil || !reflect.DeepEqual(call, hookwire.AgentCall{}))) {
			t.Errorf("%s: call %+v, error %v, want refused = %v", tool, call, err, refused)
		}
	}
}

// Only a whole token of the second version is a message that cannot be read, and the first version may carry its
// text in items.
func TestWhatOfALaunchCanBeReadAndRewritten(t *testing.T) {
	items := []any{map[string]any{"type": "text", "text": "one"}, map[string]any{"type": "skill", "name": "s"},
		map[string]any{"type": "text", "text": "Spec: x"}}
	for name, c := range map[string]struct {
		input                  map[string]any
		prompt                 string
		unreadable, rewritable bool
	}{
		"v1 one token":          {map[string]any{"message": "gAAAAB"}, "gAAAAB", false, true},
		"v2 one token":          {map[string]any{"task_name": "k", "message": "gAAAAB"}, "gAAAAB", true, false},
		"v2 a trailing newline": {map[string]any{"task_name": "k", "message": "gAAAAB\n"}, "gAAAAB\n", false, true},
		"v1 items":              {map[string]any{"items": items}, "one\nSpec: x", false, false},
		"no message":            {map[string]any{}, "", false, false},
		"a key in another case": {map[string]any{"Agent_type": "x", "Message": "y"}, "", false, false},
	} {
		tool := "spawn_agent"
		if strings.HasPrefix(name, "v2") {
			tool = "collaboration" + tool
		}
		call, err := hookwire.DecodeAgentCall(spawnInput(t, tool, c.input))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if call.Prompt != c.prompt || call.SubagentType != "" || call.Unreadable() != c.unreadable || call.Rewritable() != c.rewritable {
			t.Errorf("%s: read prompt %q type %q, unreadable %v, rewritable %v", name, call.Prompt, call.SubagentType, call.Unreadable(), call.Rewritable())
		}
	}
	for name, input := range map[string]map[string]any{
		"agent_type": {"agent_type": 1}, "message": {"message": []any{}}, "items": {"items": "x"},
	} {
		if _, err := hookwire.DecodeAgentCall(spawnInput(t, "spawn_agent", input)); err == nil {
			t.Errorf("a %s of the wrong type was read", name)
		}
	}
}

// The launch refuses a field it does not know and needs those it has, so all come back and only the message changes.
func TestARewrittenLaunchOfCodexEchoesEveryField(t *testing.T) {
	input := map[string]any{"agent_type": " trysm-builder ", "task_name": "kid", "message": "a <b> & c",
		"fork_turns": "none", "model": "m", "reasoning_effort": "low", "later": map[string]any{"n": []any{1.0, nil}}}
	call, err := hookwire.DecodeAgentCall(spawnInput(t, "collaborationspawn_agent", input))
	if err != nil {
		t.Fatal(err)
	}
	out, err := call.UpdatedInput("new <text> & more")
	if err != nil {
		t.Fatal(err)
	}
	var reply struct {
		HookSpecificOutput struct {
			HookEventName      string         `json:"hookEventName"`
			PermissionDecision string         `json:"permissionDecision"`
			UpdatedInput       map[string]any `json:"updatedInput"`
		} `json:"hookSpecificOutput"`
	}
	if err := json.Unmarshal(out, &reply); err != nil {
		t.Fatalf("%q: %v", out, err)
	}
	input["message"] = "new <text> & more"
	got := reply.HookSpecificOutput
	if got.HookEventName != "PreToolUse" || got.PermissionDecision != "allow" || !reflect.DeepEqual(got.UpdatedInput, input) {
		t.Errorf("reply = %+v, want every field of %v", got, input)
	}
}

// A hook input cut short at the bound still says what it is, since Codex writes the tool's name first.
func TestACutInputSaysWhetherItIsALaunchOfCodex(t *testing.T) {
	for data, want := range map[string]bool{
		`{"session_id":"s","tool_name":"spawn_agent","tool_input":{"message":"aaaa`:        true,
		`{"cwd":"/w","tool_name":"collaborationspawn_agent","tool_input":{"message":"aaaa`: true,
		`{"tool_name":"Agent","tool_input":{"prompt":"\"tool_name\":\"spawn_agent\"`:       false,
		`{"tool_input":{"message":"aaaa`:                                                   false,
		`not json`:                                                                         false,
	} {
		if got := hookwire.SpawnToolInput([]byte(data)); got != want {
			t.Errorf("SpawnToolInput(%s) = %v, want %v", data, got, want)
		}
	}
}
