package main

// The plugin carries the playbook layer and declares no dependency (trysm-standalone-1); a user who
// still has playbook@playbook is told how to remove it, and nothing detects it (trysm-standalone-5).

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestTheDocsTellWhoStillHasPlaybookToRemoveIt(t *testing.T) {
	readme := flatText(readRepositoryFile(t, "README.md"))
	reference := flatText(readRepositoryFile(t, "docs/reference.md"))
	for _, c := range []struct{ where, text, sentence string }{
		{"README.md (the notice)", readme, "that plugin stays after the update. While it is enabled beside trysm, both print the rules and both ask before a delivery. `claude plugin prune` removes the copy that trysm installed and nothing needs now, `claude plugin uninstall playbook@playbook` removes one you installed yourself, and `claude plugin marketplace remove playbook` removes its marketplace if you added it for trysm. trysm does not detect it."},
		{"README.md (no other plugin)", readme, "trysm is a Claude Code plugin and needs no other plugin."},
		{"docs/reference.md (the notice)", reference, "the README tells that user to run `claude plugin prune`, or `claude plugin uninstall playbook@playbook` for a copy installed by hand, and `claude plugin marketplace remove playbook` for its marketplace."},
		{"docs/reference.md (the update)", reference, "keeps it until `claude plugin prune` removes it"},
		{"docs/reference.md (no dependency)", reference, "The manifest of the plugin declares no `dependencies`, and the marketplace no `allowCrossMarketplaceDependenciesOn`"},
	} {
		if !strings.Contains(c.text, c.sentence) {
			t.Errorf("%s does not say: %s", c.where, c.sentence)
		}
	}
}

func TestTheManifestsDeclareNoDependency(t *testing.T) {
	for file, keys := range map[string][]string{
		"plugins/trysm/.claude-plugin/plugin.json": {"dependencies"},
		".claude-plugin/marketplace.json":          {"allowCrossMarketplaceDependenciesOn"},
	} {
		var manifest map[string]any
		if err := json.Unmarshal([]byte(readRepositoryFile(t, file)), &manifest); err != nil {
			t.Fatalf("%s: %v", file, err)
		}
		for _, key := range keys {
			if _, ok := manifest[key]; ok {
				t.Errorf("%s declares %q: the plugin needs no other plugin", file, key)
			}
		}
	}
}
