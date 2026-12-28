package hookwire

// The launch of an agent in Codex CLI, read in its source at rust-v0.167.0 (trysm-codex-17). Its tool is
// spawn_agent, after a namespace the user can set; the agent is agent_type and the brief is message. The
// second version of the launch requires task_name and refuses a field it does not know. The first version may
// carry its text in items in place of message.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"strings"
	"unicode"
)

// SpawnLaunch is what a call holds beyond AgentCall when it is a launch of Codex CLI.
type SpawnLaunch struct {
	// SecondVersion is true when the input has task_name.
	SecondVersion bool
	// input is the whole input, for the echo of a rewrite.
	input map[string]json.RawMessage
}

// isSpawnTool is whether tool launches an agent in Codex; a tool of an MCP server never does.
func isSpawnTool(tool string) bool {
	return strings.HasSuffix(tool, "spawn_agent") && !strings.HasPrefix(tool, "mcp__")
}

// decodeSpawnCall reads the input of a launch of Codex. Its keys are matched exactly, as Codex does.
func decodeSpawnCall(toolInput json.RawMessage, cwd string) (AgentCall, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(toolInput, &fields); err != nil {
		return AgentCall{}, fmt.Errorf("decode agent call: tool_input: %w", err)
	}
	var agent, message string
	var items []json.RawMessage
	for name, target := range map[string]any{"agent_type": &agent, "message": &message, "items": &items} {
		if raw, ok := fields[name]; ok {
			if err := json.Unmarshal(raw, target); err != nil {
				return AgentCall{}, fmt.Errorf("decode agent call: tool_input.%s: %w", name, err)
			}
		}
	}
	if message == "" {
		var texts []string
		for _, item := range items {
			if textArgument(item, "type") == "text" {
				texts = append(texts, textArgument(item, "text"))
			}
		}
		message = strings.Join(texts, "\n")
	}
	_, second := fields["task_name"]
	return AgentCall{
		Prompt: message, SubagentType: strings.TrimSpace(agent), Cwd: cwd,
		Spawn: &SpawnLaunch{SecondVersion: second, input: fields},
	}, nil
}

// Unreadable is whether nobody can read the brief: the second version declares its message encrypted, and the
// hook input has no flag for it, so a message that is one unbroken token is taken for encrypted (trysm-codex-8).
func (a AgentCall) Unreadable() bool {
	return a.Spawn != nil && a.Spawn.SecondVersion && a.Prompt != "" && strings.IndexFunc(a.Prompt, unicode.IsSpace) < 0
}

// Rewritable is whether a reply may change the prompt of the call: a launch of Codex needs a message that can
// be read, since text added to an encrypted one would spoil it, and items take no message beside them.
func (a AgentCall) Rewritable() bool {
	if a.Spawn == nil {
		return true
	}
	return textOf(a.Spawn.input["message"]) != "" && !a.Unreadable()
}

// updatedInput is the input of the launch with prompt as its message and every other field as it came.
func (s SpawnLaunch) updatedInput(prompt string) ([]byte, error) {
	message, err := json.Marshal(prompt)
	if err != nil {
		return nil, err
	}
	input := maps.Clone(s.input)
	input["message"] = message
	type specific struct {
		HookEventName      string                     `json:"hookEventName"`
		PermissionDecision string                     `json:"permissionDecision"`
		UpdatedInput       map[string]json.RawMessage `json:"updatedInput"`
	}
	return encodeLine(struct {
		HookSpecificOutput specific `json:"hookSpecificOutput"`
	}{specific{EventPreToolUse, "allow", input}})
}

// SpawnToolInput is whether a hook input, which may be cut short, is a launch of Codex: it reads the fields up
// to tool_name, which Codex writes before the input of the call.
func SpawnToolInput(data []byte) bool {
	dec := json.NewDecoder(bytes.NewReader(data))
	if open, err := dec.Token(); err != nil || open != json.Delim('{') {
		return false
	}
	for dec.More() {
		key, err := dec.Token()
		if err != nil {
			return false
		}
		var value json.RawMessage
		if err := dec.Decode(&value); err != nil {
			return false
		}
		if key == "tool_name" {
			return isSpawnTool(textOf(value))
		}
	}
	return false
}
