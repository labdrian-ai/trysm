package main

// The builder guard reads the work spec from the wiki folder of the project: docs/playbook where a project holds
// it, docs/trysm where it starts with trysm (trysm-standalone-3, -4, -24). The layouts are those of the shell
// layer (U1): a launch that cites the spec of a folder is allowed where that spec exists, and denied, with the
// spec named as not found, where it does not.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/brand"
)

func TestBuilderGuardReadsTheWorkSpecOfEitherWikiFolder(t *testing.T) {
	layouts := []struct {
		name string
		// specs are the wiki folders that hold the spec of the work f; readme says which of them hold a README.md.
		specs  []string
		readme []string
	}{
		{"only docs/playbook", []string{"docs/playbook"}, []string{"docs/playbook"}},
		{"only docs/trysm", []string{"docs/trysm"}, []string{"docs/trysm"}},
		{"both", []string{"docs/playbook", "docs/trysm"}, []string{"docs/playbook", "docs/trysm"}},
		{"docs/trysm with no README", []string{"docs/trysm"}, nil},
		{"neither", nil, nil},
	}
	for _, l := range layouts {
		t.Run(l.name, func(t *testing.T) {
			root := bgBareRepo(t)
			if err := os.RemoveAll(filepath.Join(root, "docs")); err != nil {
				t.Fatal(err)
			}
			for _, dir := range l.specs {
				bgWrite(t, root, dir+"/works/f/spec.md", bgSpec)
			}
			for _, dir := range l.readme {
				bgWrite(t, root, dir+"/README.md", "# wiki\n")
			}
			for _, cited := range []string{"docs/playbook", "docs/trysm"} {
				exists := false
				for _, dir := range l.specs {
					exists = exists || dir == cited
				}
				for _, agent := range []string{"builder", brand.Name + ":builder"} {
					for name, prompt := range map[string]string{
						"a relative path":  "Do U1.\nSpec: " + cited + "/works/f/spec.md, U1\n",
						"an absolute path": "Spec: " + filepath.Join(root, filepath.FromSlash(cited), "works", "f", "spec.md") + ", U1",
					} {
						label := agent + " cites " + cited + " by " + name
						run := bgRun(bgCall(t, root, agent, prompt))
						if exists {
							assertGuardSilent(t, label, run)
							continue
						}
						reason := decodeGuardDenial(t, run)
						if want := "cannot be read (not found)"; !strings.Contains(reason, want) {
							t.Errorf("%s: reason = %q, want it to say %q", label, reason, want)
						}
					}
				}
			}
		})
	}
}

// A unit of a spec in docs/trysm is judged as one of docs/playbook is: by the rows of its table.
func TestBuilderGuardJudgesTheUnitsOfASpecInDocsTrysm(t *testing.T) {
	root := bgBareRepo(t)
	bgWrite(t, root, "docs/trysm/works/g/spec.md", bgSpec)
	assertGuardSilent(t, "U1", bgRun(bgCall(t, root, brand.Name+":builder", "Spec: docs/trysm/works/g/spec.md, U1")))
	reason := decodeGuardDenial(t, bgRun(bgCall(t, root, brand.Name+":builder", "Spec: docs/trysm/works/g/spec.md, U2")))
	if !strings.Contains(reason, "unit U2 is not a row of the ## Units table of ") {
		t.Fatalf("reason = %q, want U2 refused as no row", reason)
	}
}

func bgWrite(t *testing.T, root, rel, content string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
