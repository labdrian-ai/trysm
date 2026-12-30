package skills

import (
	"strings"
	"testing"
)

// The hooks put the memory plan in the session and in the prompt of every subagent: the skill says so and names no other runtime's route.
func TestMemoryPlanSkillSaysTheHooksDeliverThePlan(t *testing.T) {
	repoRoot := ooQualityContractRepoRoot(t)
	text := strings.Join(strings.Fields(readRepoFile(t, repoRoot, "skills/memory-plan/SKILL.md")), " ")
	if !strings.Contains(text, "The overlay's hooks already put the same instructions in the session and in every subagent prompt.") {
		t.Error("memory-plan does not say that the hooks put the plan in the session")
	}
}

// The memory plan no longer asks for procedural candidates: the September skill and its detector
// contract are retired (procedural-memory-4), so the skill names neither the triggers nor the verb.
func TestMemoryPlanSkillNoLongerAsksForProceduralCandidates(t *testing.T) {
	repoRoot := ooQualityContractRepoRoot(t)
	text := readRepoFile(t, repoRoot, "skills/memory-plan/SKILL.md")
	for _, gone := range []string{"T1/T2", "skills candidates", "Procedural candidates"} {
		if strings.Contains(text, gone) {
			t.Errorf("memory-plan still names %q", gone)
		}
	}
}
