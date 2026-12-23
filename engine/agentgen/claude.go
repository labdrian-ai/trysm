package agentgen

import (
	"fmt"
	"strings"
)

// claudeKeys are the keys every frontmatter of a Claude agent file has, in the order project writes them.
// Two lines are optional: claudeOmitLine just before tools, for a role that omits CLAUDE.md, and the
// claudeSkillsKey line after it, for a role that preloads skills.
var claudeKeys = []string{"name", "description", "model", "effort", "tools"}

const (
	claudeOmitLine  = "omitClaudeMd: true"
	claudeSkillsKey = "skills"
)

// ClaudeInstructions is the body of a Claude agent file, read back from the shape project writes: the file must
// be a `---` line, the lines `name: `, `description: `, `model: `, `effort: ` and `tools: ` in that order, with
// `omitClaudeMd: true` before `tools: ` if the role omits CLAUDE.md, a `skills: ` line if the role has skills, a `---` line, a blank line and the body, and nothing else before the body. The error says what is not the generator's shape.
func ClaudeInstructions(data []byte) (string, error) {
	rest, ok := strings.CutPrefix(string(data), "---\n")
	if !ok {
		return "", fmt.Errorf("not an agent file the generator wrote: no opening --- line")
	}
	for _, key := range claudeKeys {
		if key == "tools" {
			rest = strings.TrimPrefix(rest, claudeOmitLine+"\n")
		}
		line, after, found := strings.Cut(rest, "\n")
		if !found || !strings.HasPrefix(line, key+": ") {
			return "", fmt.Errorf("not an agent file the generator wrote: expected the key %q next, in the order %s", key, strings.Join(claudeKeys, ", "))
		}
		rest = after
	}
	if line, after, found := strings.Cut(rest, "\n"); found && strings.HasPrefix(line, claudeSkillsKey+": ") {
		rest = after
	}
	rest, ok = strings.CutPrefix(rest, "---\n")
	if !ok {
		return "", fmt.Errorf("not an agent file the generator wrote: no closing --- line after the key tools")
	}
	body, ok := strings.CutPrefix(rest, "\n")
	if !ok {
		return "", fmt.Errorf("not an agent file the generator wrote: no blank line after the closing --- line")
	}
	return body, nil
}
