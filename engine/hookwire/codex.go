package hookwire

// The launch of an agent in Codex CLI, read in its source at rust-v0.167.0 (trysm-codex-17). Its tool is
// spawn_agent: a hook gets the first version's as that name alone, and the second's after a namespace, which it
// always has and the user can set (trysm-codex-18). The agent is agent_type and the brief is message. The second
// version refuses a field it does not know. The first ignores one, and may carry its text in items in place of
// message.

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
	// SecondVersion is true when the tool's name has something before spawn_agent.
	SecondVersion bool
	// input is the whole input, for the echo of a rewrite.
	input map[string]json.RawMessage
}

// spawnTool is the name of the tool that launches an agent in Codex, with no namespace.
const spawnTool = "spawn_agent"

// isMCPTool is whether tool is one of an MCP server, which is no launch whatever its name.
func isMCPTool(tool string) bool { return strings.HasPrefix(tool, "mcp__") }

// isSpawnTool is whether tool launches an agent in Codex.
func isSpawnTool(tool string) bool { return strings.HasSuffix(tool, spawnTool) && !isMCPTool(tool) }

// decodeSpawnCall reads the input of a launch of Codex by tool. Its keys are matched exactly, as Codex does.
func decodeSpawnCall(tool string, toolInput json.RawMessage, cwd string) (AgentCall, error) {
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
	return AgentCall{
		Prompt: message, SubagentType: strings.TrimSpace(agent), Cwd: cwd,
		Spawn: &SpawnLaunch{SecondVersion: tool != spawnTool, input: fields},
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

// SpawnToolInput is whether a hook input, which may be cut short, is a launch of Codex.
func SpawnToolInput(data []byte) bool { return isSpawnTool(cutToolName(data)) }

// cutToolName is the tool_name of a hook input that may be cut short, or "": it reads the fields up to it, and
// Codex writes it before the input of the call.
func cutToolName(data []byte) string {
	dec := json.NewDecoder(bytes.NewReader(data))
	if open, err := dec.Token(); err != nil || open != json.Delim('{') {
		return ""
	}
	for dec.More() {
		key, err := dec.Token()
		if err != nil {
			return ""
		}
		var value json.RawMessage
		if err := dec.Decode(&value); err != nil {
			return ""
		}
		if key == "tool_name" {
			return textOf(value)
		}
	}
	return ""
}
