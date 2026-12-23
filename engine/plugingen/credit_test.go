package plugingen_test

import (
	"strings"
	"testing"
)

// The playbook layer is copied from andresfrei/playbook under the MIT license, which asks that the notice of
// the copyright and of the license travel with it (trysm-standalone-1): NOTICE names the origin and its tag,
// LICENSES holds the license text, and the plugin ships both.
func TestTheCreditNamesTheOriginOfThePlaybookLayerAndThePluginShipsIt(t *testing.T) {
	notice := skillText(t, "NOTICE")
	for _, want := range []string{
		"https://github.com/andresfrei/playbook at the tag v5.11.5",
		"64ffc48280c18045f2a5f512614daa0e55944db1",
		"License: MIT, Copyright (c) 2026 Andres Frei. Full text: LICENSES/MIT-playbook.txt",
		"Not copied: its agents builder and reviewer, of which trysm has its own.",
	} {
		if !strings.Contains(notice, want) {
			t.Errorf("NOTICE does not say: %s", want)
		}
	}
	license := skillText(t, "LICENSES/MIT-playbook.txt")
	for _, want := range []string{"MIT License", "Copyright (c) 2026 Andres Frei", "Permission is hereby granted, free of charge"} {
		if !strings.Contains(license, want) {
			t.Errorf("LICENSES/MIT-playbook.txt does not hold: %s", want)
		}
	}
	files := planned(t)
	for _, rel := range []string{"NOTICE", "LICENSES/MIT-playbook.txt"} {
		f, ok := files[rel]
		if !ok {
			t.Errorf("the plugin does not ship %s", rel)
			continue
		}
		if string(f.Content) != skillText(t, rel) {
			t.Errorf("the plugin's %s differs from the repository's", rel)
		}
	}
}
