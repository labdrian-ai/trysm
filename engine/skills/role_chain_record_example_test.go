package skills

import (
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/roles"
)

// The fields of a `roles append` record are read from one example of the references, not found by the errors of
// the validator (trysm-first-use): the example is a record the engine takes as it is, the first of a chain, and
// the skill points to it.
func TestRoleChainReferencesCarryARecordThatValidates(t *testing.T) {
	raw := readRepoFile(t, skillsRepoRoot(t), "skills/role-chain/references/record.json")

	h, err := roles.ParseRoleHandoff([]byte(raw))
	if err != nil {
		t.Fatalf("references/record.json is not a record: %v", err)
	}
	if err := roles.VerifyChain([]roles.ChainRecord{{Handoff: h, Raw: []byte(raw)}}); err != nil {
		t.Errorf("references/record.json is not the first record of a chain: %v", err)
	}
	_, _, body := roleChainSkill(t)
	_, under := roleChainSections(body)
	if !strings.Contains(under["Appends"], "`references/record.json`") {
		t.Errorf("the Appends section must point to `references/record.json`:\n%s", under["Appends"])
	}
}
