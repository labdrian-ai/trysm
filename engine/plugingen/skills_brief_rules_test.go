package plugingen_test

import (
	"strings"
	"testing"
)

// U3 of lighter-role-agents: reviewer and verifier start without any CLAUDE.md, so each skill text that says what
// their brief holds names the project's rules in the line that lists it (lighter-role-agents-5). The line is found
// by how it starts, and the plugin's copy is held to the same words.
func TestTheBriefsOfTheAgentsThatReadNoClaudeMdNameTheProjectRules(t *testing.T) {
	for _, brief := range []struct {
		rel, line string
		want      []string
	}{
		{"skills/role-chain/SKILL.md", "- `trysm review bind ", []string{
			"S# criteria, the project rules to check and row sentences copied verbatim from",
			"`verifier`: the project rules its commands must follow; neither reads CLAUDE.md.",
		}},
		{"skills/role-chain/references/rounds.md", "- One reviewer. ", []string{
			"holds the project rules to check",
		}},
		{"skills/close/references/steps.md", "2. ", []string{
			"give the agent `reviewer` the spec's path, that file and the project rules to check, since it does not read CLAUDE.md.",
		}},
		{"skills/judgment-day/references/prompts-and-formats.md", "Project rules: ", []string{
			"Project rules: {the project's rules to check, from its CLAUDE.md and .claude/rules/; the judge does not read CLAUDE.md}",
		}},
		{"skills/define/references/steps.md", "   When the change the spec describes is risky", []string{
			"give the agent `reviewer` the work's name, the paths of its `spec.md` and `decisions.md`, " +
				"and the project rules the spec must follow, with no diff, and nothing else (it does not read CLAUDE.md, hence the rules): ",
		}},
	} {
		for _, rel := range []string{brief.rel, "plugins/trysm/" + brief.rel} {
			var found []string
			for _, line := range strings.Split(skillText(t, rel), "\n") {
				if strings.HasPrefix(line, brief.line) {
					found = append(found, line)
				}
			}
			if len(found) != 1 {
				t.Errorf("%s holds %d lines that start with %q, want 1", rel, len(found), brief.line)
				continue
			}
			for _, want := range brief.want {
				if !strings.Contains(found[0], want) {
					t.Errorf("the line %q of %s does not hold %q", brief.line, rel, want)
				}
			}
		}
	}
	// The judge's line stands beside the skills it is given, inside the prompt the judge receives.
	for _, rel := range []string{"skills/judgment-day/references/prompts-and-formats.md", "plugins/trysm/skills/judgment-day/references/prompts-and-formats.md"} {
		if !strings.Contains(skillText(t, rel), "\nSkills to load: {resolved SKILL.md paths}\nProject rules: ") {
			t.Errorf("%s does not give the project rules right after the skills to load", rel)
		}
	}
}
